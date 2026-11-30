//go:build linux || (darwin && cgo)

package microvm

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/sys/unix"
)

func TestHostKeyPublisherProcess(t *testing.T) {
	phase := os.Getenv("SSHVM_KEY_PHASE")
	if phase == "" {
		return
	}
	stop := func() {
		if err := os.WriteFile(os.Getenv("SSHVM_KEY_READY"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute)
		t.Fatal("publisher timeout")
	}
	_, err := publishHostKey(t.Context(), os.Getenv("SSHVM_KEY_CACHE"), func(w io.Writer) error {
		if phase == "partial" {
			if _, err := io.WriteString(w, "unfinished"); err != nil {
				return err
			}
			stop()
		}
		if err := generateHostKey(w); err != nil {
			return err
		}
		if phase == "complete" {
			stop()
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	stop()
}

func TestHostKeyRecovery(t *testing.T) {
	fingerprint := func(data []byte) string {
		t.Helper()
		s, err := ssh.ParsePrivateKey(data)
		if err != nil {
			t.Fatal(err)
		}
		return ssh.FingerprintSHA256(s.PublicKey())
	}
	for _, phase := range []string{"partial", "complete", "published"} {
		t.Run(phase, func(t *testing.T) {
			dir, ready := t.TempDir(), filepath.Join(t.TempDir(), "ready")
			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestHostKeyPublisherProcess$")
			cmd.Env = append(os.Environ(), "SSHVM_KEY_PHASE="+phase, "SSHVM_KEY_CACHE="+dir, "SSHVM_KEY_READY="+ready)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
			for deadline := time.Now().Add(5 * time.Second); ; {
				if _, err := os.Stat(ready); err == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("publisher failed to reach boundary")
				}
				time.Sleep(5 * time.Millisecond)
			}
			name, absent := pendingKey, canonicalKey
			if phase == "published" {
				name, absent = absent, name
			}
			info, err := os.Lstat(filepath.Join(dir, name))
			if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Sys().(*syscall.Stat_t).Nlink != 1 {
				t.Fatal("expected one private name", err)
			}
			if _, err := os.Lstat(filepath.Join(dir, absent)); !os.IsNotExist(err) {
				t.Fatal("unexpected second key name", err)
			}
			want := ""
			if phase != "partial" {
				data, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				want = fingerprint(data)
			}
			type result struct {
				key []byte
				err error
			}
			results := make(chan result, 4)
			for range cap(results) {
				go func() { key, err := stableHostKey(t.Context(), dir); results <- result{key, err} }()
			}
			if err := cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			cmd.Wait()
			for range cap(results) {
				select {
				case r := <-results:
					if r.err != nil {
						t.Fatal(r.err)
					}
					got := fingerprint(r.key)
					if want != "" && got != want {
						t.Fatal("identity changed during recovery")
					}
					want = got
				case <-time.After(5 * time.Second):
					t.Fatal("cache lock survived publisher")
				}
			}
			if _, err := os.Lstat(filepath.Join(dir, pendingKey)); !os.IsNotExist(err) {
				t.Fatal("pending entry survived recovery", err)
			}
		})
	}
}

func TestHostKeyUnexpectedEntriesAndRotation(t *testing.T) {
	dir := t.TempDir()
	canonical, pending := filepath.Join(dir, canonicalKey), filepath.Join(dir, pendingKey)
	original, err := stableHostKey(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(canonical, pending); err != nil {
		t.Fatal(err)
	}
	if _, err := stableHostKey(t.Context(), dir); err == nil {
		t.Fatal("accepted pending symlink")
	}
	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(canonical, pending); err != nil {
		t.Fatal(err)
	}
	if _, err := stableHostKey(t.Context(), dir); err == nil {
		t.Fatal("accepted pending hardlink")
	}
	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	var replacement bytes.Buffer
	if err := generateHostKey(&replacement); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pending, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(canonical, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := stableHostKey(t.Context(), dir); err == nil {
		t.Fatal("invalid canonical key replaced")
	}
	if err := os.WriteFile(canonical, replacement.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(dir, ".host-key-unrelated")
	if err := os.WriteFile(other, nil, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := stableHostKey(t.Context(), dir)
	if err != nil || !bytes.Equal(got, replacement.Bytes()) {
		t.Fatal("rotation lost", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pending); !os.IsNotExist(err) {
		t.Fatal("pending entry survived rotation", err)
	}
	if err := os.Remove(canonical); err != nil {
		t.Fatal(err)
	}
	if _, err := publishHostKey(t.Context(), dir, func(io.Writer) error { return io.ErrShortWrite }); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
	if _, err := os.Stat(canonical); !os.IsNotExist(err) {
		t.Fatal("published failed write")
	}
	if _, err := publishHostKey(t.Context(), dir, func(w io.Writer) error { return w.(*os.File).Close() }); !errors.Is(err, os.ErrClosed) {
		t.Fatal("candidate close error", err)
	}
	if _, err := os.Lstat(pending); !os.IsNotExist(err) {
		t.Fatal("failed candidate survived close error", err)
	}
	if err := os.Mkdir(canonical, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := stableHostKey(t.Context(), dir); err == nil {
		t.Fatal("accepted canonical directory")
	}
	if err := os.Remove(canonical); err != nil {
		t.Fatal(err)
	}
	got, err = publishHostKey(t.Context(), dir, func(w io.Writer) error {
		if err := os.WriteFile(canonical, replacement.Bytes(), 0600); err != nil {
			return err
		}
		return generateHostKey(w)
	})
	if err != nil || !bytes.Equal(got, replacement.Bytes()) {
		t.Fatal("concurrent winner replaced", err)
	}
}

type cacheEntry struct {
	inode    uint64
	mode     os.FileMode
	size     int64
	modified time.Time
}

func cacheSnapshot(t *testing.T, dir string) map[string]cacheEntry {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := make(map[string]cacheEntry, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		snapshot[entry.Name()] = cacheEntry{uint64(info.Sys().(*syscall.Stat_t).Ino), info.Mode(), info.Size(), info.ModTime()}
	}
	return snapshot
}

func TestReadOnlyHostKey(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("mode-bit denial requires an unprivileged user")
	}
	var key bytes.Buffer
	if err := generateHostKey(&key); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []string{"no-lock", "read-only-lock", "invalid", "insecure", "pending-symlink", "pending-hardlink", "pending-unreadable", "pending-valid", "pending-promotable", "missing-canonical"} {
		t.Run(tc, func(t *testing.T) {
			dir := t.TempDir()
			canonical, pending := filepath.Join(dir, canonicalKey), filepath.Join(dir, pendingKey)
			if err := os.WriteFile(canonical, key.Bytes(), 0400); err != nil {
				t.Fatal(err)
			}
			var err error
			switch tc {
			case "read-only-lock":
				err = os.WriteFile(filepath.Join(dir, ".host-key.lock"), nil, 0400)
			case "invalid":
				if err = os.Remove(canonical); err == nil {
					err = os.WriteFile(canonical, []byte("invalid"), 0400)
				}
			case "insecure":
				err = os.Chmod(canonical, 0644)
			case "pending-symlink":
				err = os.Symlink("missing", pending)
			case "pending-hardlink":
				err = os.Link(canonical, pending)
			case "pending-unreadable":
				err = os.WriteFile(pending, key.Bytes(), 0)
			case "pending-valid":
				err = os.WriteFile(pending, key.Bytes(), 0400)
			case "pending-promotable":
				err = os.Rename(canonical, pending)
			case "missing-canonical":
				err = os.Remove(canonical)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(dir, 0500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(dir, 0700) })
			before := cacheSnapshot(t, dir)
			got, err := stableHostKey(t.Context(), dir)
			if tc == "no-lock" || tc == "read-only-lock" {
				if err != nil || !bytes.Equal(got, key.Bytes()) {
					t.Fatalf("canonical key reuse: %v", err)
				}
			} else if err == nil {
				t.Fatal("expected recovery failure")
			}
			if !maps.Equal(before, cacheSnapshot(t, dir)) {
				t.Fatal("read-only cache entries changed")
			}
			if tc == "pending-promotable" {
				if err := os.Chmod(dir, 0700); err != nil {
					t.Fatal(err)
				}
				recovered, err := stableHostKey(t.Context(), dir)
				if err != nil || !bytes.Equal(recovered, key.Bytes()) {
					t.Fatalf("recover after restoring write access: %v", err)
				}
			}
		})
	}
}

// Only the longer reserved pathname exceeds the kernel's path limit.
func TestHostKeyPendingMetadataError(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	length := unix.PathMax - len(canonicalKey) - 3
	for gap := length - len(dir); gap > 1; gap = length - len(dir) {
		dir = filepath.Join(dir, strings.Repeat("x", min(180, gap-1)))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	var key bytes.Buffer
	if err := generateHostKey(&key); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, canonicalKey), key.Bytes(), 0400); err != nil {
		t.Fatal(err)
	}
	if _, err := stableHostKey(t.Context(), dir); !errors.Is(err, syscall.ENAMETOOLONG) {
		t.Fatalf("pending metadata error: %v", err)
	}
}

func testCancelIdentityLock(t *testing.T, ctx context.Context, binary, kernel, image string) {
	for _, phase := range []string{"cold", "pending"} {
		t.Run(phase, func(t *testing.T) {
			home := t.TempDir()
			first, err := launchService(t, ctx, binary, kernel, image, home, 0, 768, 1)
			if err != nil {
				t.Fatal(err)
			}
			cache := fixtureHostCache(home)
			path := filepath.Join(cache, canonicalKey)
			key, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			lockPath := filepath.Join(cache, ".host-key.lock")
			holder, err := os.Open(lockPath)
			if err != nil {
				t.Fatal(err)
			}
			defer holder.Close()
			if err := flock(holder, unix.LOCK_EX); err != nil {
				t.Fatal(err)
			}
			if phase == "pending" {
				err = os.Rename(path, filepath.Join(cache, pendingKey))
			} else {
				err = os.Remove(path)
			}
			if err != nil {
				t.Fatal(err)
			}
			before := cacheSnapshot(t, cache)
			var logs bytes.Buffer
			waiter := exec.CommandContext(ctx, binary, first.cmd.Args[1:]...)
			waiter.Env, waiter.Stderr = first.cmd.Env, &logs
			if err := waiter.Start(); err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() { waiter.Wait(); close(done) }()
			defer func() { waiter.Process.Kill(); <-done }()
			// Observe the waiter's descriptor while our independent holder still owns the lock.
			for deadline := time.Now().Add(5 * time.Second); ; {
				if processHasLockFile(t, waiter.Process.Pid, lockPath) {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("startup never opened the contended identity lock")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err := waiter.Process.Signal(syscall.SIGTERM); err != nil {
				t.Fatal(err)
			}
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("cancelled startup still waiting for the identity lock")
			}
			if !strings.Contains(logs.String(), "context canceled") || strings.Contains(logs.String(), "listening for SSH") {
				t.Fatal("startup did not exit through lock cancellation")
			}
			if !maps.Equal(before, cacheSnapshot(t, cache)) {
				t.Fatal("cancelled waiter changed the cache")
			}
			observer, err := os.Open(lockPath)
			if err != nil {
				t.Fatal(err)
			}
			err = flock(observer, unix.LOCK_EX|unix.LOCK_NB)
			observer.Close()
			if !errors.Is(err, unix.EWOULDBLOCK) {
				t.Fatalf("publisher lost its lock: %v", err)
			}
			if phase == "cold" {
				if err := os.WriteFile(path, key, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := flock(holder, unix.LOCK_UN); err != nil {
				t.Fatal(err)
			}
			next, err := launchService(t, ctx, binary, kernel, image, home, 0, 768, 1)
			if err != nil {
				t.Fatal(err)
			}
			next.sshConfig.HostKeyCallback = first.sshConfig.HostKeyCallback
			next.connect(t)
		})
	}
}

func processHasLockFile(t *testing.T, pid int, path string) bool {
	t.Helper()
	if runtime.GOOS == "darwin" {
		err := exec.CommandContext(t.Context(), "lsof", "-nP", "-a", "-p", strconv.Itoa(pid), "--", path).Run()
		var exit *exec.ExitError
		if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
			t.Fatal(err)
		}
		return err == nil
	}
	dir := filepath.Join("/proc", strconv.Itoa(pid), "fd")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if name, _ := os.Readlink(filepath.Join(dir, entry.Name())); name == path {
			return true
		}
	}
	return false
}

func TestCancelledHostKeyPublication(t *testing.T) {
	dir := t.TempDir()
	lock, err := privateKeyFile(filepath.Join(dir, ".host-key.lock"), os.O_CREATE|os.O_RDWR, true)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := flock(lock, unix.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	before := cacheSnapshot(t, dir)
	done := make(chan error, 1)
	go func() {
		_, err := stableHostKey(ctx, dir)
		done <- err
	}()
	cancel()
	if err := flock(lock, unix.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled waiter: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled waiter failed to exit")
	}
	if !maps.Equal(before, cacheSnapshot(t, dir)) {
		t.Fatal("cancelled waiter published a key")
	}
}

func TestHostKeyPublicationBarriers(t *testing.T) {
	for _, recovered := range []bool{false, true} {
		for _, failAt := range []int{1, 2, 3} {
			t.Run(fmt.Sprintf("recovered-%t-fail-%d", recovered, failAt), func(t *testing.T) {
				dir := t.TempDir()
				var identity bytes.Buffer
				if err := generateHostKey(&identity); err != nil {
					t.Fatal(err)
				}
				if recovered {
					if err := os.WriteFile(filepath.Join(dir, pendingKey), identity.Bytes(), 0600); err != nil {
						t.Fatal(err)
					}
				}
				calls := 0
				flush := func(f *os.File) error {
					calls++
					info, err := f.Stat()
					if err != nil {
						t.Fatal(err)
					}
					if info.IsDir() != (calls > 1) {
						t.Fatalf("unexpected sync target %s at %d", f.Name(), calls)
					}
					_, err = os.Stat(filepath.Join(dir, canonicalKey))
					if (err == nil) != (calls == 3) {
						t.Fatalf("canonical visibility at flush %d: %v", calls, err)
					}
					if calls == failAt {
						return syscall.EIO
					}
					return f.Sync()
				}
				gen := func(w io.Writer) error {
					if recovered {
						t.Fatal("replaced recovered candidate")
					}
					_, err := w.Write(identity.Bytes())
					return err
				}
				if _, err := publishHostKeyWithSync(t.Context(), dir, gen, flush); !errors.Is(err, syscall.EIO) {
					t.Fatalf("flush error: %v", err)
				}
				got, err := stableHostKey(t.Context(), dir)
				if err != nil || !bytes.Equal(got, identity.Bytes()) {
					t.Fatalf("retry lost identity: %v", err)
				}
			})
		}
	}
}

func TestHostKeyEnvelope(t *testing.T) {
	var b bytes.Buffer
	if err := generateHostKey(&b); err != nil {
		t.Fatal(err)
	}
	key := b.String()
	padding := strings.Repeat(" ", (64<<10)-len(key))
	for _, tc := range []struct {
		name, contents string
		valid          bool
	}{
		{"exact limit", padding + key, true},
		{"surrounding whitespace", "\t\n" + key + " \n", true},
		{"oversize", padding + key + " ", false},
		{"prefix", "notes\n" + key, false},
		{"suffix", key + "notes", false},
		{"two blocks", key + key, false},
		{"malformed prefix", "-----BEGIN BROKEN-----\n" + key, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, canonicalKey)
			if err := os.WriteFile(path, []byte(tc.contents), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := stableHostKey(t.Context(), dir)
			if tc.valid {
				if err != nil || !bytes.Equal(got, b.Bytes()) {
					t.Fatal("expected only the original PEM block", err)
				}
			} else if !errors.Is(err, errInvalidHostKey) || len(got) != 0 {
				t.Fatal("invalid key accepted or unexpected diagnostic", err)
			}
			stored, err := os.ReadFile(path)
			if err != nil || string(stored) != tc.contents {
				t.Fatal("canonical identity file changed", err)
			}
		})
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, pendingKey), []byte(key+"notes"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := stableHostKey(t.Context(), dir)
	if err != nil || bytes.HasPrefix(got, b.Bytes()) {
		t.Fatal("invalid pending key was not regenerated", err)
	}
	if _, err := ssh.ParsePrivateKey(got); err != nil {
		t.Fatal(err)
	}
}
