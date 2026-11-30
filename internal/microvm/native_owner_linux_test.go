package microvm

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func observePID(pid int) (processID, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if errors.Is(err, os.ErrNotExist) {
		return processID{}, nil
	}
	if err != nil {
		return processID{}, err
	}
	// comm may contain spaces and closing parentheses. The remaining fields start at state (3).
	end := strings.LastIndexByte(string(data), ')')
	fields := strings.Fields(string(data)[end+1:])
	if end < 0 || len(fields) < 20 {
		return processID{}, errors.New("invalid process stat")
	}
	if fields[0] == "Z" || fields[0] == "X" {
		return processID{}, nil
	}
	start, err := strconv.ParseUint(fields[19], 10, 64)
	return processID{pid, start}, err
}

func nativeBackend(ctx context.Context, g observedGuest) (processID, error) {
	pid, _, err := findChild(ctx, g.worker.pid, func(args []string) string {
		if filepath.Base(args[0]) == "cloud-hypervisor" {
			return "backend"
		}
		return ""
	})
	if err != nil || pid == 0 {
		return processID{}, err
	}
	owner, err := observePID(pid)
	if err != nil || owner.start == 0 {
		return processID{}, err
	}
	dir := fmt.Sprintf("/proc/%d/fd", pid)
	fds, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return processID{}, nil
	}
	if err != nil {
		return processID{}, err
	}
	for _, fd := range fds {
		target, err := os.Readlink(filepath.Join(dir, fd.Name()))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return processID{}, err
		}
		if target == "anon_inode:kvm-vm" || target == "anon_inode:[kvm-vm]" {
			if live, err := owner.alive(); err != nil || !live {
				return processID{}, err
			}
			return owner, nil
		}
	}
	return processID{}, nil
}

func workerStatePath(_ context.Context, pid int) (string, error) {
	dir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		name, err := os.Readlink(filepath.Join(dir, entry.Name()))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if state := observedStatePath(name); state != "" {
			return state, nil
		}
	}
	return "", nil
}

func TestBackendExecBeforeAllocation(t *testing.T) {
	d := t.TempDir()
	exe, err := exec.LookPath("sleep")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "cloud-hypervisor")
	if err := os.Symlink(exe, path); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(path, "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	owner, err := observePID(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	g := observedGuest{worker: owner, state: d}
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
	defer cancel()
	for ctx.Err() == nil {
		got, err := nativeBackend(ctx, g)
		if err != nil && ctx.Err() == nil {
			t.Fatal(err)
		}
		if got.start != 0 {
			t.Fatal("backend executable counted as an allocated VM")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

const allocationEvidence = "KVM VM descriptor held by the guest backend"

func terminateOwner(p processID) error {
	fd, err := unix.PidfdOpen(p.pid, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	live, err := p.alive()
	if err != nil || !live {
		return err
	}
	return unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0)
}

func TestRejectNonKVMDevice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "device")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := checkKVM(path); !errors.Is(err, unix.ENOTTY) {
		t.Fatal("expected KVM API diagnostic for ordinary file", err)
	}
}
