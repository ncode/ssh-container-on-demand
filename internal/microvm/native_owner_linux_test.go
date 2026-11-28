package microvm

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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
	return observePID(pid)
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
