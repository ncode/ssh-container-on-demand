//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
)

type pausedExport struct{ v1.Image }

func (p pausedExport) Layers() ([]v1.Layer, error) {
	return nil, exportBarrier()
}

// The test parent owns both ends of the subprocess handshake.
func exportBarrier() error {
	if _, err := io.WriteString(os.Stdout, "ready\n"); err != nil {
		return err
	}
	var b [1]byte
	_, err := io.ReadFull(os.Stdin, b[:])
	return err
}

func TestExportProcess(t *testing.T) {
	phase := os.Getenv("SSHVM_EXPORT_PHASE")
	if phase == "" {
		return
	}
	cache := os.Getenv("SSHVM_EXPORT_CACHE")
	if phase == "begin" {
		digest, err := empty.Image.Digest()
		if err != nil {
			t.Fatal(err)
		}
		_, err = prepareCachedRootFS(t.Context(), cache, pausedExport{empty.Image}, digest)
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	which, point, _ := strings.Cut(phase, "/")
	img, digest := recoveryImage(t, which)
	dir, err := os.Open(cache)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	name := "rootfs-v3-" + digest.Algorithm + "-" + digest.Hex + ".tar"
	s, err := registerExport(t.Context(), dir, name, false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.release(t.Context()); err != nil {
			t.Error(err)
		}
	}()
	if point == "registered" {
		if err := exportBarrier(); err != nil {
			t.Fatal(err)
		}
	}
	if point == "midwrite" {
		layers, err := img.Layers()
		if err != nil {
			t.Fatal(err)
		}
		img = pausedPayloadImage{img, &pausedPayloadLayer{Layer: layers[0]}}
	}
	if err := s.write(t.Context(), img); err != nil {
		t.Fatal(err)
	}
	if point == "complete" {
		if err := exportBarrier(); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.publish(t.Context(), (*os.File).Sync); err != nil {
		t.Fatal(err)
	}
	if point == "published" {
		if err := exportBarrier(); err != nil {
			t.Fatal(err)
		}
	}

}

func blockedExport(t *testing.T, cache, phase string) (*exec.Cmd, io.WriteCloser) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestExportProcess$")
	cmd.Env = append(os.Environ(), "SSHVM_EXPORT_CACHE="+cache, "SSHVM_EXPORT_PHASE="+phase)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); cmd.Process.Kill(); cmd.Wait() })
	ready := make(chan error, 1)
	go func() {
		var marker [6]byte
		_, err := io.ReadFull(out, marker[:])
		if err == nil && string(marker[:]) != "ready\n" {
			err = io.ErrUnexpectedEOF
		}
		ready <- err
	}()
	select {
	case err := <-ready:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("exporter did not reach barrier")
	}
	return cmd, in
}

func TestKilledExportRegistration(t *testing.T) {
	cache := t.TempDir()
	cmd, _ := blockedExport(t, cache, "begin")
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("exporter survived interruption")
	}
	digest, err := empty.Image.Digest()
	if err != nil {
		t.Fatal(err)
	}
	path, err := prepareCachedRootFS(t.Context(), cache, empty.Image, digest)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(cache)
	if err != nil || len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Fatalf("unreclaimed exporter registration: %v %v", entries, err)
	}
}

func recoveryImage(t *testing.T, name string) (v1.Image, v1.Hash) {
	t.Helper()
	img, err := mutate.AppendLayers(empty.Image, testLayer(t, tar.Header{Name: name, Mode: 0644, Size: 32768}))
	if err != nil {
		t.Fatal(err)
	}
	digest, err := img.Digest()
	if err != nil {
		t.Fatal(err)
	}
	return img, digest
}

type pausedPayloadImage struct {
	v1.Image
	layer v1.Layer
}

func (i pausedPayloadImage) Layers() ([]v1.Layer, error) { return []v1.Layer{i.layer}, nil }

type pausedPayloadLayer struct {
	v1.Layer
	passes int
}

func (l *pausedPayloadLayer) Uncompressed() (io.ReadCloser, error) {
	r, err := l.Layer.Uncompressed()
	l.passes++
	if err != nil || l.passes != 2 {
		return r, err
	}
	return &pausedReader{ReadCloser: r, remaining: 8192}, nil
}

type pausedReader struct {
	io.ReadCloser
	remaining int
}

func (r *pausedReader) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		if err := exportBarrier(); err != nil {
			return 0, err
		}
		r.remaining = -1
	}
	if r.remaining < 0 {
		return r.ReadCloser.Read(p)
	}
	n, err := r.ReadCloser.Read(p[:min(r.remaining, len(p))])
	r.remaining -= n
	return n, err
}

func stageSizes(t *testing.T, cache string) map[string]int64 {
	t.Helper()
	entries, err := os.ReadDir(cache)
	if err != nil {
		t.Fatal(err)
	}
	sizes := make(map[string]int64)
	for _, entry := range entries {
		if !stageNamePattern.MatchString(entry.Name()) {
			continue
		}
		st, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		sizes[entry.Name()] = st.Size()
	}
	return sizes
}

func TestExportRecoveryBoundaries(t *testing.T) {
	img, digest := recoveryImage(t, "original")
	other, otherDigest := recoveryImage(t, "other")
	var expected bytes.Buffer
	if err := exportRootFS(t.Context(), img, &expected); err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"registered", "midwrite", "complete", "published"} {
		for _, next := range []string{"same", "different"} {
			t.Run(phase+"-"+next, func(t *testing.T) {
				cache := t.TempDir()
				cmd, _ := blockedExport(t, cache, "original/"+phase)
				sizes := stageSizes(t, cache)
				if len(sizes) != 1 {
					t.Fatalf("unexpected stage count: %d", len(sizes))
				}
				for _, size := range sizes {
					if phase == "registered" && size != 0 || phase == "midwrite" && (size <= 0 || size >= int64(expected.Len())) ||
						(phase == "complete" || phase == "published") && size != int64(expected.Len()) {
						t.Fatalf("%s reached at %d bytes", phase, size)
					}
					t.Logf("%s interrupted with %d staging bytes", phase, size)
				}
				canonical := filepath.Join(cache, "rootfs-v3-"+digest.Algorithm+"-"+digest.Hex+".tar")
				reader, err := os.Open(canonical)
				if phase == "published" {
					if err != nil {
						t.Fatal(err)
					}
					defer reader.Close()
				} else if !os.IsNotExist(err) {
					t.Fatalf("early canonical publication: %v", err)
				}
				if err := cmd.Process.Kill(); err != nil {
					t.Fatal(err)
				}
				if cmd.Wait() == nil {
					t.Fatal("expected interrupted export")
				}
				fresh, id := img, digest
				if next == "different" {
					fresh, id = other, otherDigest
				}
				for range 2 {
					if _, err := prepareCachedRootFS(t.Context(), cache, fresh, id); err != nil {
						t.Fatal(err)
					}
					if sizes := stageSizes(t, cache); len(sizes) != 0 {
						t.Fatalf("abandoned stages: %v", sizes)
					}
				}
				if reader != nil {
					got, err := io.ReadAll(reader)
					if err != nil || !bytes.Equal(got, expected.Bytes()) {
						t.Fatal("held archive changed after recovery", err)
					}
				}
			})
		}
	}
}

func TestRecoveryWhileExporting(t *testing.T) {
	cache := t.TempDir()
	dead, _ := blockedExport(t, cache, "abandoned/midwrite")
	live, resume := blockedExport(t, cache, "live/midwrite")
	if err := dead.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	dead.Wait()
	img, id := recoveryImage(t, "different")
	disk, err := prepareCachedRootFS(t.Context(), cache, img, id)
	if err != nil {
		t.Fatal(err)
	}
	stages := stageSizes(t, cache)
	if len(stages) != 1 {
		t.Fatal("expected only the active export", stages)
	}
	held, err := os.Open(disk)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	before, err := held.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resume.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	if err := live.Wait(); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(disk)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("published inode changed", err)
	}
	var want bytes.Buffer
	if err := exportRootFS(t.Context(), img, &want); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(held)
	if err != nil || !bytes.Equal(got, want.Bytes()) || len(stageSizes(t, cache)) != 0 {
		t.Fatal("concurrent winner or stage cleanup", err)
	}
	liveImg, liveID := recoveryImage(t, "live")
	want.Reset()
	if err := exportRootFS(t.Context(), liveImg, &want); err != nil {
		t.Fatal(err)
	}
	got, err = os.ReadFile(filepath.Join(cache, "rootfs-v3-"+liveID.Algorithm+"-"+liveID.Hex+".tar"))
	if err != nil || !bytes.Equal(got, want.Bytes()) {
		t.Fatal("live export did not finish its original archive", err)
	}
}

func TestSameDigestWaitsForActiveExport(t *testing.T) {
	cache := t.TempDir()
	live, resume := blockedExport(t, cache, "live/midwrite")
	img, digest := recoveryImage(t, "live")
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	if _, err := prepareCachedRootFS(ctx, cache, img, digest); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("preparing while another same-digest export is active: %v", err)
	}

	waitCtx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	waiting := make(chan struct{})
	type result struct {
		path string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		ctx := exportWaitContext{waitCtx, sync.OnceFunc(func() { close(waiting) })}
		disk, err := prepareCachedRootFS(ctx, cache, nil, digest)
		done <- result{disk, err}
	}()
	select {
	case <-waiting:
	case res := <-done:
		t.Fatalf("waiter returned before publication: %v", res.err)
	case <-waitCtx.Done():
		t.Fatal("waiter did not reach the active export")
	}
	if _, err := resume.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	if err := live.Wait(); err != nil {
		t.Fatal(err)
	}
	res := <-done
	if res.err != nil {
		t.Fatal(res.err)
	}
	got, err := os.ReadFile(res.path)
	var want bytes.Buffer
	if exportErr := exportRootFS(t.Context(), img, &want); exportErr != nil {
		t.Fatal(exportErr)
	}
	if err != nil || !bytes.Equal(got, want.Bytes()) || len(stageSizes(t, cache)) != 0 {
		t.Fatal("waiter did not reuse the completed archive", err)
	}
}

type exportWaitContext struct {
	context.Context
	waiting func()
}

func (c exportWaitContext) Done() <-chan struct{} {
	c.waiting()
	return c.Context.Done()
}

func TestStageRecoveryPreservesUnownedEntries(t *testing.T) {
	cache := t.TempDir()
	img, id := recoveryImage(t, "test")
	canonical := "rootfs-v3-" + id.Algorithm + "-" + id.Hex + ".tar"
	stage := func() string { return filepath.Join(cache, stagePrefix+canonical+"."+rand.Text()) }
	symlink, hardlink, directory, unlocked := stage(), stage(), stage(), stage()
	replaced := stage() + ".0"
	if err := os.WriteFile(replaced, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	unrelated := filepath.Join(cache, "kept")
	if err := os.WriteFile(unrelated, []byte("kept"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(unrelated, symlink); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(unrelated, hardlink); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(cache, ".export-legacy")
	if err := os.Mkdir(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unlocked, nil, 0600); err != nil {
		t.Fatal(err)
	} // interrupted before taking the lease
	if _, err := prepareCachedRootFS(t.Context(), cache, img, id); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{symlink, hardlink, directory, legacy, unrelated, replaced} {
		if _, err := os.Lstat(p); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(unlocked); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unreclaimed partial registration", err)
	}
	if got, err := os.ReadFile(unrelated); err != nil || string(got) != "kept" {
		t.Fatal("unrelated data changed", err)
	}
}

func TestReadOnlyExportRecovery(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("mode-bit test requires an unprivileged user")
	}
	cache := t.TempDir()
	img, digest := recoveryImage(t, "warm")
	path, err := prepareCachedRootFS(t.Context(), cache, img, digest)
	if err != nil {
		t.Fatal(err)
	}
	p, _ := blockedExport(t, cache, "other/midwrite")
	if err := p.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	p.Wait()
	stages := stageSizes(t, cache)
	if len(stages) != 1 {
		t.Fatal("expected interrupted write")
	}
	if err := os.Chmod(cache, 0500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(cache, 0700) })
	warm, err := prepareCachedRootFS(t.Context(), cache, img, digest)
	if err != nil || warm != path || !maps.Equal(stages, stageSizes(t, cache)) {
		t.Fatal("read-only warm hit changed staging", err)
	}
	if err := os.Chmod(cache, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareCachedRootFS(t.Context(), cache, img, digest); err != nil || len(stageSizes(t, cache)) != 0 {
		t.Fatal("writable warm hit left staging", err)
	}
}

func TestExportCoordinationDeadline(t *testing.T) {
	cache := t.TempDir()
	img, digest := recoveryImage(t, "warm")
	if _, err := prepareCachedRootFS(t.Context(), cache, img, digest); err != nil {
		t.Fatal(err)
	}
	holder, err := os.Open(cache)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if err := flock(holder, unix.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := prepareCachedRootFS(ctx, cache, img, digest); done <- err }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		flock(holder, unix.LOCK_UN)
		<-done
		t.Fatal("warm preparation blocked after its deadline")
	}
}

func TestRecoverOpenedStageMatchesScan(t *testing.T) {
	cache := t.TempDir()
	dir, err := os.Open(cache)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	original, err := os.CreateTemp(cache, "before")
	if err != nil {
		t.Fatal(err)
	}
	defer original.Close()
	var scanned unix.Stat_t
	if err := unix.Fstat(int(original.Fd()), &scanned); err != nil {
		t.Fatal(err)
	}
	replacement, err := os.CreateTemp(cache, "after")
	if err != nil {
		t.Fatal(err)
	}
	defer replacement.Close()
	s := exportStage{dir: dir, file: replacement, name: filepath.Base(replacement.Name())}
	if err := s.reclaim(scanned, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(replacement.Name()); err != nil {
		t.Fatal("replacement did not survive", err)
	}
}

func TestExportPublicationSync(t *testing.T) {
	for _, outcome := range []string{"success", "file error", "directory error", "cancel after file sync"} {
		t.Run(outcome, func(t *testing.T) {
			dir, err := os.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer dir.Close()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			s, err := registerExport(ctx, dir, "image.tar", false)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := s.release(t.Context()); err != nil {
					t.Error(err)
				}
			}()
			if err := s.write(ctx, empty.Image); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir.Name(), s.canonical)
			var calls int
			syncFile := func(f *os.File) error {
				calls++
				_, err := os.Stat(path)
				switch calls {
				case 1:
					if f != s.file || !os.IsNotExist(err) {
						t.Fatal("archive must sync before publication", err)
					}
					if outcome == "file error" {
						return unix.EIO
					}
					if outcome == "cancel after file sync" {
						cancel()
					}
				case 2:
					if f != dir || err != nil {
						t.Fatal("directory must sync after publication", err)
					}
					if outcome == "directory error" {
						return unix.EIO
					}
				default:
					t.Fatal("unexpected sync")
				}
				return f.Sync()
			}
			err = s.publish(ctx, syncFile)
			wantCalls, wantErr := 2, error(nil)
			switch outcome {
			case "file error":
				wantCalls, wantErr = 1, unix.EIO
			case "directory error":
				wantErr = unix.EIO
			case "cancel after file sync":
				wantCalls, wantErr = 1, context.Canceled
			}
			if calls != wantCalls || !errors.Is(err, wantErr) {
				t.Fatalf("sync calls %d, error %v; want %d, %v", calls, err, wantCalls, wantErr)
			}
			_, err = os.Stat(path)
			if wantCalls == 1 && !os.IsNotExist(err) {
				t.Fatal("canonical archive published too early", err)
			}
		})
	}
}
