//go:build linux || (darwin && cgo)

package microvm

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestUnlinkedStateWithLiveOwner(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	disk := filepath.Join(dir, "disk")
	if err := os.WriteFile(disk, nil, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", "-c", `exec 3<"$1"; echo ready; exec sleep 30`, "sh", disk)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	if !bufio.NewScanner(stdout).Scan() {
		t.Fatal("fixture did not acquire resource")
	}
	owner, err := observePID(cmd.Process.Pid)
	if err != nil || owner.start == 0 {
		t.Fatal("no process identity", err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	guest := observedGuest{state: dir, backend: owner}
	if err := guest.waitUntil(time.Now().Add(50 * time.Millisecond)); err == nil {
		t.Fatal("live owner passed after unlink")
	}
	reused := guest
	reused.backend.start++
	if err := reused.waitUntil(time.Now().Add(time.Second)); err != nil {
		t.Fatal("PID reused by another process", err)
	}
	if err := reused.recover(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	unverified := guest
	unverified.backend.start = 0
	if err := unverified.recover(time.Now().Add(time.Second)); err == nil {
		t.Fatal("accepted an unverified owner")
	}
	if live, err := owner.alive(); err != nil || !live {
		t.Fatal("unrelated or unverified process was signaled", err)
	}
	primary := guest.assertTeardown(time.Now().Add(50*time.Millisecond), func() error { return nil })
	if primary == nil || !strings.Contains(primary.Error(), "backend=true") {
		t.Fatalf("lost original failure: %v", primary)
	}
	if err := cmd.Wait(); err == nil || cmd.ProcessState == nil {
		t.Fatalf("surviving child was not terminated and reaped: %v", err)
	}
	if err := guest.waitUntil(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}

}

type processID struct {
	pid   int
	start uint64
}
type observedGuest struct {
	state           string
	worker, backend processID
	root            *os.Root
	identity        os.FileInfo
}

func (p processID) alive() (bool, error) {
	if p.pid == 0 {
		return false, nil
	}
	current, err := observePID(p.pid)
	return current == p, err
}

func (g observedGuest) waitUntil(deadline time.Time) error {
	for {
		worker, err := g.worker.alive()
		if err != nil {
			return err
		}
		backend, err := g.backend.alive()
		if err != nil {
			return err
		}
		current, err := os.Lstat(g.state)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		state := err == nil
		if g.state != "" && g.root != nil && !os.SameFile(current, g.identity) {
			entries, err := fs.ReadDir(g.root.FS(), ".")
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			state = len(entries) != 0
		}
		if !worker && !backend && !state {
			return nil
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("guest teardown outstanding: worker=%t backend=%t state=%t", worker, backend, state)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Retain the original assertion even if fallback recovery succeeds.
func (g observedGuest) assertTeardown(deadline time.Time, stopService func() error) error {
	if primary := g.waitUntil(deadline); primary != nil {
		return errors.Join(primary, stopService(), g.recover(time.Now().Add(5*time.Second)))
	}
	return nil
}

func (g observedGuest) recover(deadline time.Time) error {
	var result error
	for _, owner := range []processID{g.worker, g.backend} {
		if owner.pid == 0 {
			continue
		}
		if owner.start == 0 {
			result = errors.Join(result, errors.New("unverified process identity"))
			continue
		}
		if live, err := owner.alive(); err != nil {
			result = errors.Join(result, err)
		} else if live {
			if err := terminateOwner(owner); err != nil && !errors.Is(err, syscall.ESRCH) {
				still, checkErr := owner.alive()
				if still || checkErr != nil {
					result = errors.Join(result, err, checkErr)
				}
			}
		}
	}
	owners := g
	owners.state = ""
	if err := owners.waitUntil(deadline); err != nil {
		return errors.Join(result, err)
	}
	if result != nil || g.state == "" {
		return result
	}
	current, err := os.Lstat(g.state)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if g.root == nil || g.identity == nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return errors.New("preserved unverified worker state")
	}
	var replaced error
	if current != nil && !os.SameFile(current, g.identity) {
		replaced = errors.New("preserved replaced worker state")
	}
	return errors.Join(replaced, removeWorkerState(g.state, g.root, g.identity))
}

func (s *packagedService) stopObservedService() error {
	select {
	case <-s.done:
		return nil
	default:
	}
	s.killed = true
	if err := s.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	select {
	case <-s.done:
		return nil
	case <-time.After(time.Second):
		return errors.New("test service not reaped after termination")
	}
}

func findChild(ctx context.Context, parent int, match func([]string) string) (int, string, error) {
	out, err := exec.CommandContext(ctx, "ps", "-axww", "-o", "pid=,ppid=,command=").Output()
	if err != nil {
		return 0, "", err
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[1] != strconv.Itoa(parent) {
			continue
		}
		if value := match(fields[2:]); value != "" {
			pid, err := strconv.Atoi(fields[0])
			return pid, value, err
		}
	}
	return 0, "", nil
}

// Each observed service owns one connection, so its direct child identifies the worker before SSH.
func observeGuest(t *testing.T, s *packagedService) (net.Conn, *observedGuest) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", s.address, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	g := new(observedGuest)
	t.Cleanup(func() {
		conn.Close()
		if g.root != nil {
			defer g.root.Close()
		}
		if t.Failed() {
			if err := errors.Join(s.stopObservedService(), g.recover(time.Now().Add(5*time.Second))); err != nil {
				t.Error(err)
			}
			if g.worker.start == 0 {
				t.Error("worker ownership was not established before setup failed")
			}
			return
		}
		if err := g.assertTeardown(time.Now().Add(5*time.Second), s.stopObservedService); err != nil {
			t.Error(err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for g.backend.start == 0 {
		if ctx.Err() != nil {
			t.Fatalf("guest allocation not observed (worker captured=%t)", g.worker.start != 0)
		}
		if g.worker.start == 0 {
			pid, _, err := findChild(ctx, s.cmd.Process.Pid, func(args []string) string {
				for _, arg := range args {
					if arg == WorkerCommand {
						return arg
					}
				}
				return ""
			})
			if err != nil {
				t.Fatal(err)
			}
			if pid != 0 {
				g.worker, err = observePID(pid)
				if err != nil {
					t.Fatal(err)
				}
			}
		}
		if g.worker.start != 0 && g.state == "" {
			g.state, err = workerStatePath(ctx, g.worker.pid)
			if err != nil {
				t.Fatal(err)
			}
		}
		if g.state != "" && g.root == nil {
			g.root, err = os.OpenRoot(g.state)
			if err != nil {
				t.Fatal(err)
			}
			g.identity, err = fs.Stat(g.root.FS(), ".")
			if err != nil {
				t.Fatal(err)
			}
		}
		if g.state != "" {
			g.backend, err = nativeBackend(ctx, *g)
			if err != nil {
				t.Fatal(err)
			}
		}
		if g.backend.start == 0 {
			time.Sleep(10 * time.Millisecond)
		}
	}
	t.Logf("observed %s", allocationEvidence)
	return conn, g
}

func observedStatePath(name string) string {
	name = strings.TrimPrefix(name, "/private")
	base := filepath.Base(name)
	suffix, ok := strings.CutPrefix(base, stateDirPrefix)
	if !ok || filepath.Dir(name) != "/tmp" {
		return ""
	}
	if _, err := strconv.ParseUint(suffix, 10, 32); err != nil {
		return ""
	}
	return name
}

func TestRecoveryPreservesReplacedState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	info, err := fs.Stat(root.FS(), ".")
	if err != nil {
		t.Fatal(err)
	}
	g := observedGuest{state: path, root: root, identity: info}
	if err := root.WriteFile("rootfs.ext4", []byte("owned"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := g.waitUntil(time.Now()); err == nil {
		t.Error("relocated resources passed teardown")
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(path, "keep")
	if err := os.WriteFile(marker, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := g.recover(time.Now().Add(time.Second)); err == nil {
		t.Fatal("accepted replaced directory")
	}
	if entries, err := fs.ReadDir(root.FS(), "."); err != nil || len(entries) != 0 {
		t.Error("original resources survived recovery", entries, err)
	}
	if b, err := os.ReadFile(marker); err != nil || string(b) != "keep" {
		t.Fatal("removed replacement", err)
	}
}
