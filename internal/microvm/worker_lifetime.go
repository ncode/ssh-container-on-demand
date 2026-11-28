//go:build linux || (darwin && cgo)

package microvm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// RunWorker owns a single VM until it stops or its serving process exits.
func RunWorker(dir, kernel, rootfs string, resources Resources, hostname string) error {
	for _, fd := range []int{3, 4, 5} {
		syscall.CloseOnExec(fd)
	}
	parent := os.NewFile(3, "parent-lifetime")
	state := os.NewFile(4, "worker-state")
	defer parent.Close()
	defer state.Close()
	initrd := os.NewFile(5, "initramfs")
	defer initrd.Close()
	err := runOwnedWorker(dir, parent, state, func(ctx context.Context) error {
		if info, err := initrd.Stat(); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return errors.New("worker requires an inherited initramfs")
		}
		return runWorkerVM(ctx, dir, kernel, initrd, rootfs, resources, hostname)
	})
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func runOwnedWorker(dir string, parent, state *os.File, run func(context.Context) error) error {
	parentInfo, err := parent.Stat()
	if err != nil || parentInfo.Mode()&os.ModeNamedPipe == 0 {
		return errors.New("worker requires an inherited parent-lifetime pipe")
	}
	info, err := state.Stat()
	if err != nil {
		return fmt.Errorf("stat inherited worker state: %w", err)
	}
	if !info.IsDir() || info.Mode().Perm() != 0700 || filepath.Dir(dir) != "/tmp" ||
		!strings.HasPrefix(filepath.Base(dir), stateDirPrefix) {
		return errors.New("invalid inherited worker state directory")
	}
	owned := func() bool {
		current, err := os.Lstat(dir)
		return err == nil && os.SameFile(info, current)
	}
	if !owned() {
		return errors.New("worker state path does not identify inherited directory")
	}
	cleanup := func() {
		if owned() {
			if err := os.RemoveAll(dir); err != nil {
				log.Printf("remove microVM state: %v", err)
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	defer close(done)
	defer cleanup()
	go func() {
		// The worker inherits only the read end, so abrupt parent death delivers EOF.
		if _, err := io.Copy(io.Discard, parent); errors.Is(err, os.ErrClosed) {
			return
		}
		cancel()
		timer := time.NewTimer(3 * time.Second)
		defer timer.Stop()
		select {
		case <-done:
		case <-timer.C:
			cleanup()
			os.Exit(1)
		}
	}()
	return run(ctx)
}
