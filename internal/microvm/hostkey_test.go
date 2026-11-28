//go:build linux || (darwin && cgo)

package microvm

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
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
	_, err := publishHostKey(os.Getenv("SSHVM_KEY_CACHE"), func(w io.Writer) error {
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
				go func() { key, err := stableHostKey(dir); results <- result{key, err} }()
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
	original, err := stableHostKey(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(canonical, pending); err != nil {
		t.Fatal(err)
	}
	if _, err := stableHostKey(dir); err == nil {
		t.Fatal("accepted pending symlink")
	}
	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(canonical, pending); err != nil {
		t.Fatal(err)
	}
	if _, err := stableHostKey(dir); err == nil {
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
	if _, err := stableHostKey(dir); err == nil {
		t.Fatal("invalid canonical key replaced")
	}
	if err := os.WriteFile(canonical, replacement.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(dir, ".host-key-unrelated")
	if err := os.WriteFile(other, nil, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := stableHostKey(dir)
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
	if _, err := publishHostKey(dir, func(io.Writer) error { return io.ErrShortWrite }); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
	if _, err := os.Stat(canonical); !os.IsNotExist(err) {
		t.Fatal("published failed write")
	}
	if _, err := publishHostKey(dir, func(w io.Writer) error { return w.(*os.File).Close() }); !errors.Is(err, os.ErrClosed) {
		t.Fatal("candidate close error", err)
	}
	if _, err := os.Lstat(pending); !os.IsNotExist(err) {
		t.Fatal("failed candidate survived close error", err)
	}
	if err := os.Mkdir(canonical, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := stableHostKey(dir); err == nil {
		t.Fatal("accepted canonical directory")
	}
	if err := os.Remove(canonical); err != nil {
		t.Fatal(err)
	}
	got, err = publishHostKey(dir, func(w io.Writer) error {
		if err := os.WriteFile(canonical, replacement.Bytes(), 0600); err != nil {
			return err
		}
		return generateHostKey(w)
	})
	if err != nil || !bytes.Equal(got, replacement.Bytes()) {
		t.Fatal("concurrent winner replaced", err)
	}
}
