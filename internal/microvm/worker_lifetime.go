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
)

const handoffLimit = 512

// RunWorker owns a single VM until it stops or its serving process exits.
func RunWorker(kernel, rootfs string, resources Resources) error {
	for _, fd := range []int{3, 4, 5} {
		syscall.CloseOnExec(fd)
	}
	parent := os.NewFile(3, "parent-lifetime")
	defer parent.Close()
	report := os.NewFile(4, "worker-startup")
	defer report.Close()
	initrd := os.NewFile(5, "initramfs")
	defer initrd.Close()
	err := runOwnedWorker(parent, func(_ context.Context, dir string) error {
		if info, err := initrd.Stat(); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return errors.New("worker requires an inherited initramfs")
		}
		return sendWorkerState(report, dir)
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

func sendWorkerState(report *os.File, dir string) error {
	_, err := fmt.Fprintln(report, filepath.Base(dir))
	return errors.Join(err, report.Close())
}

func receiveWorkerState(ctx context.Context, report *os.File) (string, error) {
	stop := context.AfterFunc(ctx, func() { report.Close() })
	defer stop()
	data, err := io.ReadAll(io.LimitReader(report, handoffLimit+1))
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", err
	}
	frame, ok := strings.CutSuffix(string(data), "\n")
	if !ok || len(data) > handoffLimit {
		return "", errors.New("incomplete worker startup response")
	}
	if cause, ok := strings.CutPrefix(frame, "!"); ok {
		return "", errors.New(cause)
	}
	suffix, ok := strings.CutPrefix(frame, stateDirPrefix)
	n, err := strconv.ParseUint(suffix, 10, 32)
	if !ok || err != nil || strconv.FormatUint(n, 10) != suffix {
		return "", errors.New("invalid worker state name")
	}
	return filepath.Join("/tmp", frame), nil
}

func runOwnedWorker(parent *os.File, announce func(context.Context, string) error, run func(context.Context, string) error) error {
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
	dir, err := os.MkdirTemp("/tmp", stateDirPrefix)
	if err != nil {
		return err
	}
	state, err := os.OpenRoot(dir)
	if err != nil {
		return errors.Join(err, os.Remove(dir))
	}
	defer state.Close()
	identity, err := fs.Stat(state.FS(), ".")
	if err != nil {
		return errors.Join(err, os.Remove(dir))
	}
	cleanup := func() {
		if err := removeWorkerState(dir, state, identity); err != nil {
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
	serial, err := state.OpenFile("serial.log", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if err := serial.Close(); err != nil {
		return err
	}
	if err := announce(ctx, dir); err != nil {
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
	if err == nil {
		for _, entry := range entries {
			err = errors.Join(err, state.RemoveAll(entry.Name()))
		}
	}
	if current, e := os.Lstat(dir); e == nil && os.SameFile(identity, current) {
		err = errors.Join(err, os.Remove(dir))
	}
	return err
}
