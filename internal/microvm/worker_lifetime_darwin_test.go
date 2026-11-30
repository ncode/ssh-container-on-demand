//go:build cgo

package microvm

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"

	"syscall"
	"testing"
	"time"
)

func TestWorkerSurvivesOnlyWithParent(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	start := func(t *testing.T, phase string) (*exec.Cmd, string, int) {
		t.Helper()
		parent := exec.Command(executable, "-test.run=^TestWorkerLifetimeHelper$", "--", "parent", phase)
		ready, err := parent.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		parent.Stderr = os.Stderr
		if err := parent.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if parent.ProcessState == nil {
				_ = parent.Process.Kill()
				_ = parent.Wait()
			}
		})
		pidLine := make(chan string, 1)
		go func() {
			line, _ := bufio.NewReader(ready).ReadString('\n')
			pidLine <- line
		}()
		select {
		case line := <-pidLine:
			var pid int
			var dir string
			if _, err := fmt.Sscan(line, &pid, &dir); err != nil || pid < 2 || filepath.Dir(dir) != "/tmp" {
				t.Fatalf("invalid worker reply %q", line)
			}
			return parent, dir, pid
		case <-time.After(5 * time.Second):
			t.Fatal("worker fixture never started")
			return nil, "", 0
		}
	}
	waitFor := func(t *testing.T, why string, ready func() bool) {
		t.Helper()
		deadline := time.Now().Add(8 * time.Second)
		for !ready() {
			if time.Now().After(deadline) {
				t.Fatal(why)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	connect := func(t *testing.T, dir string) net.Conn {
		t.Helper()
		var conn net.Conn
		waitFor(t, "worker never exposed relay", func() bool {
			conn, _ = net.DialTimeout("unix", filepath.Join(dir, "ssh.sock"), time.Second)
			return conn != nil
		})
		t.Cleanup(func() { conn.Close() })
		if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
			t.Fatal(err)
		}
		return conn
	}
	_, independent, _ := start(t, "relay")
	sibling := connect(t, independent)
	for _, phase := range []string{"startup", "relay", "stuck"} {
		t.Run(phase, func(t *testing.T) {
			parent, dir, pid := start(t, phase)
			waitFor(t, "worker never created its private disk", func() bool {
				_, err := os.Stat(filepath.Join(dir, "rootfs.ext4"))
				return err == nil
			})
			if phase == "relay" {
				connect(t, dir)
			}
			if err := parent.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			_ = parent.Wait()
			waitFor(t, "worker or its private state survived parent exit", func() bool {
				_, err := os.Stat(dir)
				return os.IsNotExist(err) && errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
			})
		})
	}
	if _, err := io.WriteString(sibling, "ok"); err != nil {
		t.Fatal(err)
	}
	data := make([]byte, 2)
	if _, err := io.ReadFull(sibling, data); err != nil || string(data) != "ok" {
		t.Fatalf("independent relay = %q, %v", data, err)
	}
}

func TestWorkerLifetimeHelper(t *testing.T) {
	var args []string
	for i, arg := range os.Args {
		if arg == "--" {
			args = os.Args[i+1:]
			break
		}
	}
	if len(args) != 2 {
		return
	}
	role, phase := args[0], args[1]
	if role == "parent" {
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer writer.Close()
		report, startup, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer report.Close()
		child := exec.Command(os.Args[0], "-test.run=^TestWorkerLifetimeHelper$", "--", "worker", phase)
		child.ExtraFiles = []*os.File{reader, startup}
		child.Stderr = os.Stderr
		err = child.Start()
		reader.Close()
		startup.Close()
		if err != nil {
			t.Fatal(err)
		}
		owned, err := receiveWorkerState(t.Context(), report)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write([]byte{1}); err != nil {
			t.Fatal(err)
		}
		defer owned.root.Close()
		fmt.Fprintln(os.Stdout, child.Process.Pid, owned.dir)
		_ = child.Wait()
		return
	}
	parent, state := os.NewFile(3, "parent-lifetime"), os.NewFile(4, "worker-state")
	defer parent.Close()
	defer state.Close()
	if err := runOwnedWorker(parent, func(_ context.Context, owned *workerState) error { return sendWorkerState(state, owned) }, func(ctx context.Context, dir string) error {
		if err := os.WriteFile(filepath.Join(dir, "rootfs.ext4"), nil, 0600); err != nil {
			return err
		}
		switch phase {
		case "startup":
			<-ctx.Done()
			return nil
		case "stuck":
			time.Sleep(time.Hour)
			return nil
		}
		listener, err := net.Listen("unix", filepath.Join(dir, "ssh.sock"))
		if err != nil {
			return err
		}
		defer listener.Close()
		stop := context.AfterFunc(ctx, func() { listener.Close() })
		defer stop()
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		defer conn.Close()
		stopConn := context.AfterFunc(ctx, func() { conn.Close() })
		defer stopConn()
		_, _ = io.Copy(conn, conn)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
