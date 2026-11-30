package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// Only Read and Write participate in runTerminal. The peer controls when either completes.
type gatedTerminalChannel struct {
	ssh.Channel
	blocked chan struct{}
	credit  chan struct{}
	closed  chan struct{}
	once    sync.Once
	output  bytes.Buffer
}

func (c *gatedTerminalChannel) Write(data []byte) (int, error) {
	c.once.Do(func() { close(c.blocked) })
	select {
	case <-c.credit:
		return c.output.Write(data)
	case <-c.closed:
		return 0, io.ErrClosedPipe
	}
}

func (c *gatedTerminalChannel) Read([]byte) (int, error) {
	<-c.closed
	return 0, io.EOF
}

func TestTerminalDeliveryAfterExit(t *testing.T) {
	for _, scenario := range []string{"zero", "nonzero", "peer-close"} {
		t.Run(scenario, func(t *testing.T) {
			var request struct {
				Term                                   string
				Width, Height, PixelWidth, PixelHeight uint32
				Modes                                  string
			}
			term, err := allocateTerminal(ssh.Marshal(request))
			if err != nil {
				t.Fatal(err)
			}
			defer term.close()
			ch := &gatedTerminalChannel{blocked: make(chan struct{}), credit: make(chan struct{}), closed: make(chan struct{})}
			closePeer := sync.OnceFunc(func() { close(ch.closed) })
			defer closePeer()
			status := 0
			if scenario == "nonzero" {
				status = 23
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			path := filepath.Join(t.TempDir(), "pid")
			cmd := exec.Command("sh", "-c", `echo $$ > "$1"; printf tail; exit "$2"`, "sh", path, strconv.Itoa(status))
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			cmd.WaitDelay = 50 * time.Millisecond
			var input sync.WaitGroup
			done := make(chan error, 1)
			wait, err := startSession(ctx, ch, cmd, term, &input)
			if err != nil {
				t.Fatal(err)
			}
			go func() { done <- wait() }()
			select {
			case <-ch.blocked:
			case <-time.After(2 * time.Second):
				t.Fatal("output never reached credit gate")
			}
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
			if err != nil {
				t.Fatal(err)
			}
			for until := time.Now().Add(time.Second); ; {
				if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
					break
				}
				if time.Now().After(until) {
					t.Fatal("direct child was not reaped")
				}
				time.Sleep(time.Millisecond)
			}
			select {
			case <-done:
				t.Fatal("returned before peer granted credit")
			case <-time.After(2 * cmd.WaitDelay):
			}
			if scenario == "peer-close" {
				closePeer()
				cancel()
			} else {
				close(ch.credit)
			}
			select {
			case err = <-done:
			case <-time.After(time.Second):
				t.Fatal("output relay did not finish")
			}
			closePeer()
			input.Wait()
			if scenario == "peer-close" {
				return
			}
			if ch.output.String() != "tail" {
				t.Fatal("final output", ch.output.String())
			}
			var exit *exec.ExitError
			if status == 0 && err != nil || status != 0 && (!errors.As(err, &exit) || exit.ExitCode() != status) {
				t.Fatalf("direct status %d: %v", status, err)
			}
		})
	}
}
