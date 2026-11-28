//go:build linux || (darwin && cgo)

package microvm

import (
	"bufio"
	"bytes"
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
	checkPTYRequests(t, client)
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

func checkPTYRequests(t *testing.T, client *ssh.Client) {
	t.Helper()
	for _, test := range []string{"before-exec", "before-shell", "before-close", "during-start", "raw", "cooked", "foreground"} {
		t.Run("pty-"+test, func(t *testing.T) {
			s, err := client.NewSession()
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			deadline := time.AfterFunc(5*time.Second, func() { s.Close() })
			defer deadline.Stop()
			var before string
			if test == "before-close" {
				before, err = realGuestCommand(client, "ls -1 /dev/pts")
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := s.RequestPty("xterm", 24, 80, nil); err != nil {
				t.Fatal(err)
			}
			switch test {
			case "raw", "cooked":
				want := "A\nB\r\nC\r\nD"
				if test == "cooked" {
					want = "A\r\nB\r\r\nC\r\r\nD"
				}
				b, err := s.CombinedOutput("exec /bin/sshvm-pty-probe " + test)
				exit, ok := err.(*ssh.ExitError)
				if !ok || exit.ExitStatus() != 23 || string(b) != want {
					t.Fatalf("%s bytes % x, want % x, exit %v", test, b, want, err)
				}
			case "foreground":
				out, err := s.StdoutPipe()
				if err != nil {
					t.Fatal(err)
				}
				if err := s.Start("exec /bin/sshvm-pty-probe foreground"); err != nil {
					t.Fatal(err)
				}
				line, err := bufio.NewReader(out).ReadString('\n')
				var direct, leader, member, background int
				if _, parseErr := fmt.Sscan(line, &direct, &leader, &member, &background); parseErr != nil || err != nil || direct < 2 || leader < 2 || member < 2 || background < 2 {
					t.Fatalf("foreground fixture %q: %v %v", line, parseErr, err)
				}
				if _, err := realGuestCommand(client, fmt.Sprintf("test ! -e /proc/%d && test -e /proc/%d", leader, member)); err != nil {
					t.Fatal(err)
				}
				start := time.Now()
				if err := s.Close(); err != nil {
					t.Fatal(err)
				}
				check := fmt.Sprintf("for i in $(seq 1 80); do if test ! -e /proc/%d && test ! -e /proc/%d; then exit 0; fi; sleep 0.025; done; exit 1", direct, member)
				if _, err := realGuestCommand(client, check); err != nil {
					t.Fatal("foreground member survived channel cleanup:", err)
				}
				if _, err := realGuestCommand(client, fmt.Sprintf("kill -0 %d", background)); err != nil {
					t.Fatal("unrelated background job was lost:", err)
				}
				t.Logf("collected leaderless foreground job in %v", time.Since(start).Round(time.Millisecond))
			default:
				for _, size := range [][2]int{{30, 85}, {36, 90}} {
					if err := s.WindowChange(size[0], size[1]); err != nil {
						t.Fatal(err)
					}
				}
				switch test {
				case "before-exec":
					out, err := s.Output("stty size")
					if err != nil || string(out) != "36 90\r\n" {
						t.Fatalf("first exec size %q: %v", out, err)
					}
				case "before-close":
					if err := s.Setenv("LANG", "C"); err != nil {
						t.Fatal("resized channel blocked:", err)
					}
					if err := s.Close(); err != nil {
						t.Fatal(err)
					}
					until := time.Now().Add(time.Second)
					for {
						nodes, err := realGuestCommand(client, "ls -1 /dev/pts")
						if err != nil {
							t.Fatal(err)
						}
						if nodes == before {
							break
						}
						if time.Now().After(until) {
							t.Fatalf("PTY remained after closing before shell: %q, previously %q", nodes, before)
						}
						time.Sleep(10 * time.Millisecond)
					}
				case "before-shell":
					var out bytes.Buffer
					s.Stdout = &out
					s.Stdin = strings.NewReader("stty size; exit\n")
					if err := s.Shell(); err != nil {
						t.Fatal(err)
					}
					if err := s.Wait(); err != nil || !strings.Contains(out.String(), "36 90\r\n") {
						t.Fatalf("first shell size %q: %v", out.String(), err)
					}
				case "during-start":
					var out bytes.Buffer
					s.Stdout = &out
					resized := make(chan error, 1)
					go func() { resized <- s.WindowChange(40, 100) }()
					err := s.Run("for i in $(seq 1 80); do test \"$(stty size)\" = '40 100' && break; sleep 0.025; done; stty size")
					if resizeErr := <-resized; resizeErr != nil || err != nil || out.String() != "40 100\r\n" {
						t.Fatalf("startup resize %q: %v %v", out.String(), resizeErr, err)
					}
				}
			}
		})
	}
}
