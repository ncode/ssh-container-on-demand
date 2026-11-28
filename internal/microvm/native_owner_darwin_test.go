//go:build cgo

package microvm

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ncode/ssh-container-on-demand/internal/microvm/testdata/procsignal"
	"golang.org/x/sys/unix"
)

func observePID(pid int) (processID, error) {
	rows, err := unix.SysctlKinfoProcSlice("kern.proc.pid", pid)
	if err != nil || len(rows) == 0 {
		return processID{}, err
	}
	p := rows[0].Proc
	if p.P_stat == 5 { // Darwin SZOMB has released its resources.
		return processID{}, nil
	}
	return processID{pid, uint64(p.P_starttime.Nano())}, nil
}

func nativeBackend(ctx context.Context, g observedGuest) (processID, error) {
	// The per-VM XPC process holds this guest's private disk independently of the worker.
	output, err := exec.CommandContext(ctx, "lsof", "-nP", "-t", "--", filepath.Join(g.state, "rootfs.ext4")).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 && ctx.Err() == nil {
		return processID{}, nil
	}
	if err != nil {
		return processID{}, err
	}
	for _, v := range strings.Fields(string(output)) {
		pid, err := strconv.Atoi(v)
		if err != nil {
			return processID{}, err
		}
		if pid == g.worker.pid {
			continue
		}
		id, err := observePID(pid)
		if err != nil {
			return processID{}, err
		}
		name, err := exec.CommandContext(ctx, "ps", "-p", v, "-o", "comm=").Output()
		if err != nil {
			if errors.As(err, &exit) && exit.ExitCode() == 1 {
				continue
			}
			return processID{}, err
		}
		if filepath.Base(strings.TrimSpace(string(name))) == "com.apple.Virtualization.VirtualMachine" {
			return id, nil
		}
	}
	return processID{}, nil
}

func workerStatePath(ctx context.Context, pid int) (string, error) {
	out, err := exec.CommandContext(ctx, "lsof", "-nP", "-a", "-p", strconv.Itoa(pid), "-Fn").Output()
	if err != nil {
		return "", err
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		if name, ok := strings.CutPrefix(line, "n"); ok {
			if state := observedStatePath(name); state != "" {
				return state, nil
			}
		}
	}
	return "", nil
}

func terminateOwner(p processID) error { return procsignal.Terminate(p.pid, p.start) }

const allocationEvidence = "native VM process holding the private guest disk"
