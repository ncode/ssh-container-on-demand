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
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 6 && os.Args[1] == WorkerCommand {
		os.Args = append([]string{os.Args[0], "-test.run=^TestMicroVMWorkerHelper$", "--"}, os.Args[1:]...)
	}
	os.Exit(m.Run())
}

// The second connection wakes Accept after the first guest is already serving.
type interruptedListener struct {
	net.Listener
	accepted int
}

func (l *interruptedListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err == nil {
		l.accepted++
		if l.accepted == 2 {
			c.Close()
			cause := syscall.EMFILE
			if runtime.GOOS == "linux" {
				cause = syscall.EHOSTUNREACH
			}
			return nil, &net.OpError{Op: "accept", Err: os.NewSyscallError("accept", cause)}
		}
	}
	return c, err
}

func TestServeDisposableGuests(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.raw")
	if err := os.WriteFile(base, []byte("base"), 0400); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	initrd, err := anonymousArchive(strings.NewReader("boot fixture"))
	if err != nil {
		t.Fatal(err)
	}
	defer initrd.Close()
	server := &Server{executable: executable, image: openTestArchive(t, base), kernel: initrd, initrd: initrd, resources: Resources{CPUs: 2, MemoryMiB: 768, DiskSizeMiB: 384}, maxConnections: 2, bootTimeout: 5 * time.Second}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	var serveErr error
	go func() {
		serveErr = server.Serve(ctx, &interruptedListener{Listener: listener})
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("server did not stop")
		}
	})
	connect := func() (net.Conn, string) {
		t.Helper()
		conn, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(conn, "SSH-client\r\n"); err != nil {
			t.Fatal(err)
		}
		reader := bufio.NewReader(conn)
		banner, err := reader.ReadString('\n')
		if err != nil || banner != "SSH-testvm\r\n" {
			t.Fatalf("banner = %q, error = %v", banner, err)
		}
		path, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		return conn, strings.TrimSuffix(path, "\n")
	}
	first, firstDir := connect()
	wake, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	wake.Close()
	second, secondDir := connect()
	if firstDir == secondDir {
		t.Fatal("guest state directories must be distinct")
	}
	for _, path := range []string{filepath.Join(firstDir, "session"), filepath.Join(secondDir, "session")} {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != "changed" {
			t.Fatalf("disk %s = %q, error = %v", path, data, err)
		}
	}
	data, err := os.ReadFile(base)
	if err != nil || string(data) != "base" {
		t.Fatalf("base disk = %q, error = %v", data, err)
	}
	third, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer third.Close()
	third.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, err = third.Read(make([]byte, 1))
	if err == nil {
		t.Fatal("excess client was not closed")
	}
	if timeout, ok := err.(net.Error); ok && timeout.Timeout() {
		t.Fatalf("excess client timed out instead of being closed: %v", err)
	}
	first.Close()
	deadline := time.Now().Add(3 * time.Second)
	for {
		_, err := os.Stat(firstDir)
		if os.IsNotExist(err) {
			break
		}
		if err != nil || time.Now().After(deadline) {
			t.Fatalf("first guest directory still exists or cannot be inspected: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
		if serveErr != nil {
			t.Fatalf("Serve: %v", serveErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server did not stop")
	}
	if _, err := os.Stat(secondDir); !os.IsNotExist(err) {
		t.Fatalf("second guest directory not removed: %v", err)
	}
	second.Close()
}

func TestMicroVMWorkerHelper(t *testing.T) {
	var args []string
	for i, arg := range os.Args {
		if arg == "--" {
			args = os.Args[i+1:]
			break
		}
	}
	if args == nil {
		return
	}
	if len(args) != 5 || args[0] != WorkerCommand {
		t.Fatalf("unexpected worker arguments: %q", args)
	}
	if got := strings.Join(args[1:4], " "); got != "2 768 384" {
		t.Fatalf("worker resources = %q", got)
	}
	parent := os.NewFile(3, "lifetime")
	defer parent.Close()
	report := os.NewFile(4, "worker-startup")
	defer report.Close()
	err := runOwnedWorker(parent, func(_ context.Context, state *workerState) error { return sendWorkerState(report, state) }, func(ctx context.Context, dir string) error {
		boot := os.NewFile(5, "initramfs")
		defer boot.Close()
		fixture := make([]byte, 12)
		if _, err := boot.ReadAt(fixture, 0); err != nil || string(fixture) != "boot fixture" {
			t.Fatalf("boot descriptor: %v", err)
		}
		root := os.NewFile(7, "rootfs")
		defer root.Close()
		data, err := io.ReadAll(io.NewSectionReader(root, 0, 512))
		if err != nil || string(data) != "base" {
			t.Fatalf("root filesystem = %q, error = %v", data, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "session"), []byte("changed"), 0600); err != nil {
			t.Fatal(err)
		}
		listener, err := net.Listen("unix", filepath.Join(dir, "ssh.sock"))
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		stop := context.AfterFunc(ctx, func() { listener.Close() })
		defer stop()
		first, err := listener.Accept()
		if err != nil {
			t.Fatal(err)
		}
		first.Close()
		conn, err := listener.Accept()
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(10 * time.Second))
		if runtime.GOOS == "linux" {
			line, err := bufio.NewReader(conn).ReadString('\n')
			if err != nil || line != "CONNECT 22\n" {
				return fmt.Errorf("vsock request %q: %v", line, err)
			}
			if _, err := io.WriteString(conn, "OK 123\n"); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(conn, "SSH-testvm\r\n"); err != nil {
			t.Fatal(err)
		}
		line, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil || line != "SSH-client\r\n" {
			t.Fatalf("client banner = %q, error = %v", line, err)
		}
		if _, err := fmt.Fprintln(conn, dir); err != nil {
			t.Fatal(err)
		}
		conn.SetDeadline(time.Time{})
		if _, err := io.Copy(io.Discard, conn); err != nil {
			t.Fatal(err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBootTimeout(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "sshvm-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	socket := filepath.Join(dir, "ssh.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				io.Copy(io.Discard, conn)
			}()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()
	conn, err := waitForSSH(ctx, socket, make(chan struct{}))
	if conn != nil {
		conn.Close()
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("waitForSSH error = %v, want deadline exceeded", err)
	}
}

type failedAccept struct {
	net.Listener
	err    error
	cancel context.CancelFunc
}

func (l failedAccept) Accept() (net.Conn, error) {
	if l.cancel != nil {
		l.cancel()
	}
	return nil, l.err
}
func (l failedAccept) Close() error { return nil }

func TestAcceptFailureShutdown(t *testing.T) {
	server := &Server{maxConnections: 1}
	if err := server.Serve(t.Context(), failedAccept{err: syscall.EINVAL}); !errors.Is(err, syscall.EINVAL) {
		t.Fatalf("permanent accept error: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := server.Serve(ctx, failedAccept{err: syscall.ENFILE, cancel: cancel}); err != nil {
		t.Fatal(err)
	}
}

func TestDelayedSSHBanner(t *testing.T) {
	for _, outcome := range []string{"ready", "cancel", "exit"} {
		t.Run(outcome, func(t *testing.T) {
			dir, err := os.MkdirTemp("/tmp", "sshvm-probe-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(dir)
			socket := filepath.Join(dir, "s")
			l, err := net.Listen("unix", socket)
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			exited := make(chan struct{})
			go func() {
				for {
					conn, err := l.Accept()
					if err != nil {
						return
					}
					go func() {
						defer conn.Close()
						if runtime.GOOS == "linux" {
							conn.SetReadDeadline(time.Now().Add(2 * time.Second))
							if _, err := bufio.NewReader(conn).ReadString('\n'); err != nil {
								return
							}
							fmt.Fprintln(conn, "OK 123")
						}
						switch outcome {
						case "ready":
							time.Sleep(350 * time.Millisecond)
							fmt.Fprint(conn, "SSH-test\r\n")
						case "exit":
							close(exited)
							<-ctx.Done()
						case "cancel":
							cancel()
							<-ctx.Done()
						}
					}()
				}
			}()
			conn, err := waitForSSH(ctx, socket, exited)
			if outcome == "ready" {
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Close()
				got, err := bufio.NewReader(conn).ReadString('\n')
				if err != nil || got != "SSH-test\r\n" {
					t.Fatalf("banner %q: %v", got, err)
				}
				return
			}
			want := error(context.Canceled)
			if outcome == "exit" {
				want = errVMExited
			}
			if !errors.Is(err, want) {
				t.Fatalf("got %v, want %v", err, want)
			}
		})
	}
}
