//go:build linux || (darwin && cgo)

package microvm

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func checkTerminalDrain(t *testing.T, client *ssh.Client) {
	t.Helper()
	for _, scenario := range []string{"0", "23", "close-after-exit", "close-running", "resize"} {
		t.Run("pty-"+scenario, func(t *testing.T) {
			s, err := client.NewSession()
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err = s.RequestPty("xterm", 24, 80, nil); err != nil {
				t.Fatal(err)
			}
			out, err := s.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			in, err := s.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			r := bufio.NewReader(out)
			if scenario == "resize" {
				if err = s.Start("stty -echo; echo ready; read word; for i in $(seq 1 50); do test \"$(stty size)\" = \"36 90\" && break; sleep 0.02; done; stty size; echo \"$word\""); err != nil {
					t.Fatal(err)
				}
				if line, err := r.ReadString('\n'); err != nil || strings.TrimSpace(line) != "ready" {
					t.Fatalf("terminal readiness: %q %v", line, err)
				}
				if err = s.WindowChange(36, 90); err != nil {
					t.Fatal(err)
				}
				// The request is asynchronous. Poll from the shell until it has applied.
				if _, err = io.WriteString(in, "final\n"); err != nil {
					t.Fatal(err)
				}
				b, err := io.ReadAll(r)
				if err != nil || s.Wait() != nil || strings.TrimSpace(strings.ReplaceAll(string(b), "\r", "")) != "36 90\nfinal" {
					t.Fatalf("terminal input and resize: %q %v", b, err)
				}
				return
			}
			code := 0
			if scenario == "23" {
				code = 23
			}
			script := fmt.Sprintf("trap '' HUP; ready=/tmp/ready-$$; (test -t 1 && touch \"$ready\" && exec sleep 8) & child=$!; while test ! -f \"$ready\"; do sleep 0.01; done; echo $$ $child $(tty); exit %d", code)
			if scenario == "close-running" {
				script = "echo $$ $$ $(tty); exec sleep 8"
			}
			if err = s.Start(script); err != nil {
				t.Fatal(err)
			}
			line, err := r.ReadString('\n')
			var direct, child int
			var tty string
			if _, e := fmt.Sscan(line, &direct, &child, &tty); err != nil || e != nil || direct < 2 || child < 2 || !strings.HasPrefix(tty, "/dev/pts/") {
				t.Fatalf("terminal marker %q: %v %v", line, err, e)
			}
			if _, err = strconv.ParseUint(strings.TrimPrefix(tty, "/dev/pts/"), 10, 32); err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			if scenario == "close-after-exit" {
				_, err = realGuestCommand(client, fmt.Sprintf("while test -e /proc/%d; do sleep 0.02; done", direct))
				if err != nil {
					t.Fatal(err)
				}
			}
			if strings.HasPrefix(scenario, "close-") {
				if err = s.Close(); err != nil {
					t.Fatal(err)
				}
			} else {
				err = s.Wait()
				if code == 0 && err != nil {
					t.Fatal(err)
				}
				if code != 0 {
					exit, ok := err.(*ssh.ExitError)
					if !ok || exit.ExitStatus() != code {
						t.Fatalf("status: %v", err)
					}
				}
				t.Logf("direct exit %d in %s", code, time.Since(start).Round(time.Millisecond))
			}
			// Closing the PTY master also removes its devpts node.
			test := fmt.Sprintf("for i in $(seq 1 80); do test ! -e %s && test ! -e /proc/%d && break; sleep 0.025; done; test ! -e %s && test ! -e /proc/%d", tty, direct, tty, direct)
			if scenario != "close-running" {
				test += fmt.Sprintf(" && test -e /proc/%d", child)
			}
			if _, err := realGuestCommand(client, test); err != nil || time.Since(start) > 5*time.Second {
				t.Fatalf("PTY cleanup or sibling check failed after %s: %v", time.Since(start), err)
			}
		})
	}
}
