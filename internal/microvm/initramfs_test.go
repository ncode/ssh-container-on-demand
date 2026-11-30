//go:build linux || (darwin && cgo)

package microvm

import (
	"bytes"
	"crypto/ed25519"
	"errors"
	"github.com/ncode/ssh-container-on-demand/internal/guestconfig"
	"golang.org/x/crypto/ssh"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/iotest"
	"time"
)

func TestAnonymousArchive(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	want := []byte("fixture")
	f, err := anonymousArchive(bytes.NewReader(want))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got := make([]byte, len(want))
	if _, err := f.ReadAt(got, 0); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("read archive: %v", err)
	}
	if _, err := f.Write(want); err == nil {
		t.Fatal("archive remains writable")
	}
	if _, err := anonymousArchive(iotest.ErrReader(io.ErrUnexpectedEOF)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("write error: %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatalf("named temporary files: %d, %v", len(files), err)
	}
	t.Setenv("TMPDIR", filepath.Join(dir, "missing"))
	if _, err := anonymousArchive(bytes.NewReader(want)); err == nil {
		t.Fatal("created archive in missing directory")
	}
}

func TestArchivePreparationInterrupted(t *testing.T) {
	if os.Getenv("SSHVM_ARCHIVE_CHILD") == "1" {
		_, err := anonymousArchive(io.MultiReader(bytes.NewBufferString("fixture"), os.Stdin))
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	dir := t.TempDir()
	child := exec.Command(os.Args[0], "-test.run=^TestArchivePreparationInterrupted$")
	child.Env = append(os.Environ(), "SSHVM_ARCHIVE_CHILD=1", "TMPDIR="+dir)
	input, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if child.ProcessState == nil {
			child.Process.Kill()
			child.Wait()
		}
	})
	done := make(chan error, 1)
	go func() { _, err := input.Write(make([]byte, 1<<20)); done <- err }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("preparation never consumed fixture")
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	var exit *exec.ExitError
	if err := child.Wait(); !errors.As(err, &exit) {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatalf("interrupted archive left %d names: %v", len(files), err)
	}
}

func TestPublicKeyInputs(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := PrepareInitramfs(t.Context(), fifo, guestconfig.Account{}); done <- err }()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "microvm.ssh_public_key") {
			t.Fatal(err)
		}
	case <-time.After(500 * time.Millisecond):
		f, err := os.OpenFile(fifo, os.O_WRONLY|syscall.O_NONBLOCK, 0)
		if err == nil {
			f.Close()
		}
		t.Fatal("public-key FIFO blocked startup")
	}
	name := filepath.Join(dir, "key")
	key, err := ssh.NewPublicKey(make(ed25519.PublicKey, ed25519.PublicKeySize))
	if err != nil {
		t.Fatal(err)
	}
	data := ssh.MarshalAuthorizedKey(key)
	if err := os.WriteFile(name, append(data, bytes.Repeat([]byte(" "), 1<<20)...), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareInitramfs(t.Context(), name, guestconfig.Account{}); err == nil || !strings.Contains(err.Error(), "microvm.ssh_public_key") {
		t.Fatal("oversized key", err)
	}
	if err := os.WriteFile(name, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(name, name+".link"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{name, name + ".link"} {
		got, err := readPublicKeyFile(path)
		if err != nil || !bytes.Equal(got, data) {
			t.Fatal("valid key", err)
		}
	}
}
