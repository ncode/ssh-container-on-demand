//go:build linux || (darwin && cgo)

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
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestWorkerHandoffFrame(t *testing.T) {
	for _, frame := range []string{"", "sshvm-123", "../sshvm-123\n", "sshvm-123\nextra", "sshvm-4294967296\n"} {
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(writer, frame)
		writer.Close()
		_, err = receiveWorkerState(t.Context(), reader)
		reader.Close()
		if err == nil {
			t.Errorf("accepted incomplete or invalid frame %q", frame)
		}
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	if _, err := receiveWorkerState(ctx, reader); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestHandoffRejectsReplacedDirectory(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", stateDirPrefix)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(dir)
	state, err := openWorkerState(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer state.root.Close()
	displaced := dir + ".old"
	if err := os.Rename(dir, displaced); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(displaced)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := sendWorkerState(w, state); err != nil {
		t.Fatal(err)
	}
	if received, err := receiveWorkerState(t.Context(), r); err == nil {
		received.root.Close()
		t.Fatal("accepted a replacement directory before acknowledgement")
	}
}

func handoffMarker(t *testing.T, scratch, name, value string) {
	t.Helper()
	path := filepath.Join(scratch, name)
	if err := os.WriteFile(path+".tmp", []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		t.Fatal(err)
	}
}

func awaitMarker(t *testing.T, scratch, name string) string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		b, err := os.ReadFile(filepath.Join(scratch, name))
		if err == nil {
			return string(b)
		}
		if !errors.Is(err, os.ErrNotExist) || time.Now().After(deadline) {
			t.Fatalf("waiting for %s: %v", name, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestHandoffProcess(t *testing.T) {
	role, phase, scratch := os.Getenv("SSHVM_HANDOFF_ROLE"), os.Getenv("SSHVM_HANDOFF_PHASE"), os.Getenv("SSHVM_HANDOFF_SCRATCH")
	if role == "" {
		return
	}
	if role == "server" {
		boot, err := anonymousArchive(strings.NewReader("boot fixture"))
		if err != nil {
			t.Fatal(err)
		}
		defer boot.Close()
		server := Server{executable: os.Args[0], image: boot, initrd: boot, maxConnections: 1, bootTimeout: 8 * time.Second}
		if path := os.Getenv("SSHVM_HANDOFF_IMAGE"); path != "" {
			server.image = openTestArchive(t, path)
			kernel, err := OpenKernel(os.Getenv("SSHVM_TEST_KERNEL"))
			if err != nil {
				t.Fatal(err)
			}
			defer kernel.Close()
			configured, err := NewServer(t.Context(), server.image, kernel, boot, Resources{CPUs: 1, MemoryMiB: 768}, 1, 8*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			server = *configured
		}
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		handoffMarker(t, scratch, "address", listener.Addr().String())
		first := true
		err = server.serve(t.Context(), listener, func(cmd *exec.Cmd) error {
			fault := phase
			if !first {
				fault = "ready"
			}
			first = false // The fixture admits one connection at a time.
			if fault == "before-spawn" {
				for _, f := range cmd.ExtraFiles[:2] {
					info, e := f.Stat()
					if e != nil || info.Mode()&os.ModeNamedPipe == 0 {
						return errors.New("expected anonymous startup descriptors")
					}
				}
				handoffMarker(t, scratch, "boundary", "before")
				select {}
			}
			if fault == "exec-failure" {
				cmd.Path = filepath.Join(scratch, "missing-worker")
				err := cmd.Start()
				handoffMarker(t, scratch, "boundary", "exec")
				return err
			}
			cmd.Args = []string{os.Args[0], "-test.run=^TestHandoffProcess$"}
			cmd.Env = append(os.Environ(), "SSHVM_HANDOFF_ROLE=worker", "SSHVM_HANDOFF_PHASE="+fault)
			return cmd.Start()
		})
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	parent, report := os.NewFile(3, "lifetime"), os.NewFile(4, "startup")
	defer parent.Close()
	defer report.Close()
	markWorker := func(dir string) {
		id, err := observePID(os.Getpid())
		if err != nil || id.start == 0 {
			t.Fatal("worker identity", err)
		}
		handoffMarker(t, scratch, "boundary", fmt.Sprintf("%d %d %s", id.pid, id.start, dir))
	}
	if phase == "before-ack-exit" {
		parent.Close()
		dir, err := os.MkdirTemp("/tmp", stateDirPrefix)
		if err != nil {
			t.Fatal(err)
		}
		state, err := openWorkerState(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer state.root.Close()
		if err := state.root.WriteFile("serial.log", []byte("ready"), 0600); err != nil {
			t.Fatal(err)
		}
		markWorker(dir)
		awaitMarker(t, scratch, "captured")
		if err := sendWorkerState(report, state); err != nil {
			t.Fatal(err)
		}
		return
	}
	err := runOwnedWorker(parent, func(ctx context.Context, state *workerState) error {
		dir := state.dir
		if phase == "ready" || phase == "blocked-output" || strings.HasPrefix(phase, "ack-") {
			return sendWorkerState(report, state)
		}
		if phase == "partial" || phase == "cancel" || phase == "truncated" {
			if _, err := report.WriteString(filepath.Base(dir)); err != nil {
				return err
			}
		}
		id, err := observePID(os.Getpid())
		if err != nil || id.start == 0 {
			return fmt.Errorf("read worker identity: %v", err)
		}
		handoffMarker(t, scratch, "boundary", fmt.Sprintf("%d %d %s", id.pid, id.start, dir))
		if phase == "truncated" {
			return report.Close()
		}
		<-ctx.Done()
		return ctx.Err()
	}, func(ctx context.Context, dir string) error {
		if strings.HasPrefix(phase, "ack-") {
			id, err := observePID(os.Getpid())
			if err != nil || id.start == 0 {
				return fmt.Errorf("read acknowledged worker identity: %v", err)
			}
			handoffMarker(t, scratch, "boundary", fmt.Sprintf("%d %d %s", id.pid, id.start, dir))
			<-ctx.Done()
			return ctx.Err()
		}
		if phase != "ready" && phase != "blocked-output" {
			return errors.New("backend started before handoff")
		}
		ln, err := net.Listen("unix", filepath.Join(dir, "ssh.sock"))
		if err != nil {
			return err
		}
		defer ln.Close()
		stop := context.AfterFunc(ctx, func() { ln.Close() })
		defer stop()
		c, err := ln.Accept()
		if err != nil {
			return err
		}
		defer c.Close()
		if runtime.GOOS == "linux" {
			request, err := bufio.NewReader(c).ReadString('\n')
			if err != nil || request != "CONNECT 22\n" {
				return errors.New("expected vsock connection request")
			}
			if _, err := io.WriteString(c, "OK 123\n"); err != nil {
				return err
			}
		}
		if _, err = io.WriteString(c, "SSH-handoff-ready\n"); err != nil {
			return err
		}
		if phase == "blocked-output" {
			c.SetWriteDeadline(time.Now().Add(300 * time.Millisecond))
			var data [32 << 10]byte
			for {
				if _, err := c.Write(data[:]); err != nil {
					if !errors.Is(err, os.ErrDeadlineExceeded) {
						return err
					}
					break
				}
			}
			markWorker(dir)
		}
		<-ctx.Done()
		return ctx.Err()
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestWorkerHandoffLifecycle(t *testing.T) { checkWorkerHandoff(t, "", nil) }

func checkWorkerHandoff(t *testing.T, image string, independent func(*testing.T)) {
	t.Helper()
	for _, phase := range []string{"before-spawn", "after-create", "partial", "exec-failure", "truncated", "cancel", "replacement", "ack-normal", "ack-kill", "ack-replacement", "blocked-output", "before-ack-exit"} {
		t.Run(phase, func(t *testing.T) {
			scratch := t.TempDir()
			p := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestHandoffProcess$")
			p.Env = append(os.Environ(), "GORACE=atexit_sleep_ms=0", "SSHVM_HANDOFF_ROLE=server", "SSHVM_HANDOFF_PHASE="+phase, "SSHVM_HANDOFF_SCRATCH="+scratch, "SSHVM_HANDOFF_IMAGE="+image)
			p.Stderr = os.Stderr
			if err := p.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if p.ProcessState == nil {
					p.Process.Kill()
					p.Wait()
				}
			})
			address := awaitMarker(t, scratch, "address")
			dial := func() net.Conn {
				c, err := net.DialTimeout("tcp", address, time.Second)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { c.Close() })
				c.SetDeadline(time.Now().Add(5 * time.Second))
				return c
			}
			conn := dial()
			event := awaitMarker(t, scratch, "boundary")
			if phase == "before-spawn" {
				other, err := os.MkdirTemp("/tmp", stateDirPrefix)
				if err != nil {
					t.Fatal(err)
				}
				defer os.Remove(other)
				if state, err := workerStatePath(t.Context(), p.Process.Pid); err != nil || state != "" {
					t.Fatal("server holds worker state before spawn", state, err)
				}
				pid, _, err := findChild(t.Context(), p.Process.Pid, func([]string) string { return "child" })
				if err != nil || pid != 0 {
					t.Fatal("unexpected child before spawn", err)
				}
			}
			g := observedGuest{}
			if phase != "before-spawn" && phase != "exec-failure" {
				if _, err := fmt.Sscan(event, &g.worker.pid, &g.worker.start, &g.state); err != nil || g.worker.start == 0 || observedStatePath(g.state) == "" {
					t.Fatalf("unexpected worker state %q", event)
				}
			}
			original := g.state
			if strings.HasPrefix(phase, "ack-") || phase == "blocked-output" || phase == "before-ack-exit" {
				owned, err := openWorkerState(original)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					defer owned.root.Close()
					if t.Failed() {
						if err := removeWorkerState(original, owned.root, owned.identity); err != nil {
							t.Error(err)
						}
					}
				})
			}
			if phase == "before-ack-exit" {
				handoffMarker(t, scratch, "captured", "ready")
			}
			if phase == "replacement" || phase == "ack-replacement" {
				dir := g.state
				if err := os.Rename(dir, dir+".moved"); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { os.RemoveAll(dir + ".moved") })
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { os.RemoveAll(dir) })
				if err := os.WriteFile(filepath.Join(dir, "keep"), []byte("retained"), 0600); err != nil {
					t.Fatal(err)
				}
				g.state = ""
				t.Cleanup(func() {
					if b, err := os.ReadFile(filepath.Join(dir, "keep")); err != nil || string(b) != "retained" {
						t.Fatal("replacement removed", err)
					}
				})
			}
			start := time.Now()
			switch phase {
			case "before-spawn", "after-create", "partial":
				if err := p.Process.Kill(); err != nil {
					t.Fatal(err)
				}
				p.Wait()
			case "ack-kill", "ack-replacement", "blocked-output":
				if err := terminateOwner(g.worker); err != nil {
					t.Fatal(err)
				}
			case "truncated", "exec-failure", "before-ack-exit":
				var b [1]byte
				if _, err := conn.Read(b[:]); !errors.Is(err, io.EOF) {
					t.Fatalf("first client still open: %v", err)
				}
			default:
				conn.Close()
			}
			if err := g.waitUntil(start.Add(5 * time.Second)); err != nil {
				t.Fatal(err)
			}
			elapsed := time.Since(start)
			if p.ProcessState == nil {
				deadline := start.Add(5 * time.Second)
				for {
					next := dial()
					next.SetReadDeadline(deadline)
					line, _ := bufio.NewReader(next).ReadString('\n')
					next.Close()
					if line == "SSH-handoff-ready\n" {
						break
					}
					if time.Now().After(deadline) {
						t.Fatal("next connection did not acquire released slot")
					}
					time.Sleep(10 * time.Millisecond)
				}
			}
			if phase == "ack-replacement" {
				if entries, err := os.ReadDir(original + ".moved"); err != nil || len(entries) != 0 {
					t.Fatalf("contents of displaced original remain: %v, %v", entries, err)
				}
			}
			if independent != nil {
				independent(t)
			}
			t.Logf("handoff cleanup in %s", elapsed.Round(time.Millisecond))
		})
	}
}

func TestCapturedStatePreservesReplacement(t *testing.T) {
	for _, nonempty := range []bool{false, true} {
		dir := filepath.Join(t.TempDir(), "state")
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		old, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(dir, dir+".old"); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		replacement, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if nonempty {
			if err := os.WriteFile(filepath.Join(dir, "keep"), []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if err := captureAndRemoveState(dir, old); err != nil {
			t.Fatal(err)
		}
		current, err := os.Stat(dir)
		if err != nil || !os.SameFile(replacement, current) {
			t.Fatal("lost replacement", err)
		}
		if nonempty {
			if data, err := os.ReadFile(filepath.Join(dir, "keep")); err != nil || string(data) != "keep" {
				t.Fatal("lost marker", err)
			}
		}
	}
}
