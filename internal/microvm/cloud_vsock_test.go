//go:build linux || (darwin && cgo)

package microvm

import (
	"bufio"
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCloudVSockPreservesBanner(t *testing.T) {
	for _, response := range []struct {
		name, data string
		valid      bool
	}{
		{"banner shares packet with acknowledgement", "OK 1002\nSSH-test-banner\r\n", true},
		{"unexpected acknowledgement", "NO 1002\n", false},
		{"long acknowledgement", "OK 0000000000000000000000000000000000000000000000000000000000000000\n", false},
	} {
		t.Run(response.name, func(t *testing.T) {
			dir, err := os.MkdirTemp("/tmp", "sshvm-vsock-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(dir)
			socket := filepath.Join(dir, "vsock")
			l, err := net.Listen("unix", socket)
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			server := make(chan string, 1)
			go func() {
				conn, err := l.Accept()
				if err != nil {
					server <- err.Error()
					return
				}
				defer conn.Close()
				conn.SetDeadline(time.Now().Add(time.Second))
				line, _ := bufio.NewReader(conn).ReadString('\n')
				_, _ = io.WriteString(conn, response.data)
				server <- line
			}()
			dialer := &net.Dialer{Timeout: time.Second}
			conn, err := dialCloudVSock(context.Background(), dialer, socket)
			if line := <-server; line != "CONNECT 22\n" {
				t.Fatalf("unexpected Cloud Hypervisor request %q", line)
			}
			if !response.valid {
				if conn != nil {
					conn.Close()
				}
				if err == nil {
					t.Fatal("accepted invalid acknowledgement")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			banner, err := io.ReadAll(conn)
			if err != nil || string(banner) != "SSH-test-banner\r\n" {
				t.Fatalf("banner = %q, %v", banner, err)
			}
		})
	}
}
