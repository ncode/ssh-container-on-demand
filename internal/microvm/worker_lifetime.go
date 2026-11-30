//go:build linux || (darwin && cgo)

package microvm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const workerStateParent = "/tmp"

const handoffLimit = 512

// RunWorker owns a single VM until it stops or its serving process exits.
func RunWorker(resources Resources) error {
	for _, fd := range []int{3, 4, 5, 6, 7} {
		syscall.CloseOnExec(fd)
	}
	parent := os.NewFile(3, "parent-lifetime")
	defer parent.Close()
	report := os.NewFile(4, "worker-startup")
	defer report.Close()
	initrd := os.NewFile(5, "initramfs")
	defer initrd.Close()
	kernel := os.NewFile(6, "kernel")
	defer kernel.Close()
	rootfs := os.NewFile(7, "root filesystem")
	defer rootfs.Close()
	err := runOwnedWorker(parent, func(_ context.Context, state *workerState) error {
		if info, err := initrd.Stat(); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return errors.New("worker requires an inherited initramfs")
		}
		if info, err := kernel.Stat(); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return errors.New("worker requires an inherited kernel")
		}
		return sendWorkerState(report, state)
	}, func(ctx context.Context, dir string) error {
		hostname := vmHostname(strings.TrimPrefix(filepath.Base(dir), stateDirPrefix))
		return runWorkerVM(ctx, dir, kernel, initrd, rootfs, resources, hostname)
	})
	if errors.Is(err, context.Canceled) {
		return nil
	}
	if err != nil {
		// The startup pipe is already closed if the parent received the state.
		message := err.Error()
		_, _ = fmt.Fprintln(report, "!"+message[:min(len(message), handoffLimit-2)])
	}
	return err
}

type workerState struct {
	dir      string
	root     *os.Root
	identity os.FileInfo
}

func openWorkerState(dir string) (*workerState, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	info, err := root.Stat(".")
	if err != nil {
		root.Close()
		return nil, err
	}
	return &workerState{dir, root, info}, nil
}

func (s *workerState) fileID() string {
	stat := s.identity.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d:%d", stat.Dev, stat.Ino)
}

func sendWorkerState(report *os.File, state *workerState) error {
	_, err := fmt.Fprintln(report, filepath.Base(state.dir), state.fileID())
	return errors.Join(err, report.Close())
}

func receiveWorkerState(ctx context.Context, report *os.File) (*workerState, error) {
	stop := context.AfterFunc(ctx, func() { report.Close() })
	defer stop()
	data, err := io.ReadAll(io.LimitReader(report, handoffLimit+1))
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	frame, ok := strings.CutSuffix(string(data), "\n")
	if !ok || len(data) > handoffLimit {
		return nil, errors.New("incomplete worker startup response")
	}
	if cause, ok := strings.CutPrefix(frame, "!"); ok {
		return nil, errors.New(cause)
	}
	name, id, _ := strings.Cut(frame, " ")
	suffix, ok := strings.CutPrefix(name, stateDirPrefix)
	n, err := strconv.ParseUint(suffix, 10, 32)
	if !ok || err != nil || strconv.FormatUint(n, 10) != suffix {
		return nil, errors.New("invalid worker state name")
	}
	state, err := openWorkerState(filepath.Join(workerStateParent, name))
	if err != nil {
		return nil, err
	}
	// Both processes hold the directory open across the acknowledgement.
	if state.fileID() != id {
		state.root.Close()
		return nil, errors.New("worker state identity changed before acknowledgement")
	}
	return state, nil
}

func runOwnedWorker(parent *os.File, announce func(context.Context, *workerState) error, run func(context.Context, string) error) error {
	info, err := parent.Stat()
	if err != nil || info.Mode()&os.ModeNamedPipe == 0 {
		return errors.New("worker requires an inherited parent-lifetime pipe")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	accepted := make(chan struct{})
	go func() {
		defer cancel()
		var b [1]byte
		if _, err := io.ReadFull(parent, b[:]); err != nil || b[0] != 1 {
			return
		}
		close(accepted)
		_, _ = io.Copy(io.Discard, parent)
	}()
	dir, err := os.MkdirTemp(workerStateParent, stateDirPrefix)
	if err != nil {
		return err
	}
	state, err := openWorkerState(dir)
	if err != nil {
		return errors.Join(err, os.Remove(dir))
	}
	defer state.root.Close()
	cleanup := func() {
		if err := removeWorkerState(dir, state.root, state.identity); err != nil {
			log.Printf("remove microVM state: %v", err)
		}
	}
	done := make(chan struct{})
	defer close(done)
	defer cleanup()
	stop := context.AfterFunc(ctx, func() {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			cleanup()
			os.Exit(1)
		}
	})
	defer stop()
	serial, err := state.root.OpenFile("serial.log", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if err := serial.Close(); err != nil {
		return err
	}
	if err := announce(ctx, state); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-accepted:
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return run(ctx, dir)
}

func removeWorkerState(dir string, state *os.Root, identity os.FileInfo) error {
	// Remove contents through the held directory, even if its name was replaced.
	entries, err := fs.ReadDir(state.FS(), ".")
	if errors.Is(err, os.ErrNotExist) {
		err = nil // The worker may already have unlinked the directory.
	} else if err == nil {
		for _, entry := range entries {
			err = errors.Join(err, state.RemoveAll(entry.Name()))
		}
	}
	current, statErr := os.Lstat(dir)
	switch {
	case errors.Is(statErr, os.ErrNotExist):
	case statErr != nil:
		err = errors.Join(err, statErr)
	case os.SameFile(identity, current):
		err = errors.Join(err, captureAndRemoveState(dir, identity))
	}
	return err
}

// Capture the name before checking its identity. A replacement can arrive after the caller's Lstat.
func captureAndRemoveState(dir string, identity os.FileInfo) (result error) {
	private, err := os.MkdirTemp(filepath.Dir(dir), ".sshvm-clean-")
	if err != nil {
		return err
	}
	defer func() {
		if err := syscall.Rmdir(private); err != nil {
			result = errors.Join(result, fmt.Errorf("retained cleanup directory %s: %w", private, err))
		}
	}()
	captured := filepath.Join(private, "state")
	if err := os.Rename(dir, captured); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	current, err := os.Lstat(captured)
	if err == nil && os.SameFile(identity, current) {
		if err = syscall.Rmdir(captured); err == nil {
			return nil
		}
	}
	// Restore a displaced entry without overwriting a newer occupant of the original name.
	return errors.Join(err, renameNoReplace(unix.AT_FDCWD, captured, dir))
}
