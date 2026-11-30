//go:build linux || (darwin && cgo)

package microvm

import (
	"bytes"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

type waitingGuest struct {
	net.Conn
	write, read    chan struct{}
	wrote, reading sync.Once
}

func (g *waitingGuest) Write(p []byte) (int, error) {
	g.wrote.Do(func() { close(g.write) })
	return g.Conn.Write(p)
}

func (g *waitingGuest) Read(p []byte) (int, error) {
	g.reading.Do(func() { close(g.read) })
	return g.Conn.Read(p)
}

func TestRelayClientLifetime(t *testing.T) {
	for _, mode := range []string{"end-of-stream", "reset", "resumed", "handoff", "shutdown"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			l, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			peer, err := net.DialTCP("tcp4", nil, l.Addr().(*net.TCPAddr))
			if err != nil {
				t.Fatal(err)
			}
			defer peer.Close()
			client, err := l.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			guest, reader := net.Pipe()
			defer guest.Close()
			defer reader.Close()
			g := &waitingGuest{Conn: guest, write: make(chan struct{}), read: make(chan struct{})}
			prefix, tail := []byte("buffered at startup"), []byte("received during relay")
			buffered := &readerConn{Conn: client, reader: io.MultiReader(bytes.NewReader(prefix), client)}
			if mode == "handoff" {
				if err := peer.CloseWrite(); err != nil {
					t.Fatal(err)
				}
			}
			done := make(chan error, 1)
			go func() { done <- relayClient(client, buffered, g) }()
			for _, started := range []chan struct{}{g.write, g.read} {
				select {
				case <-started:
				case <-time.After(time.Second):
					t.Fatal("relay did not enter both guest operations")
				}
			}
			if mode != "handoff" {
				if _, err := peer.Write(tail); err != nil {
					t.Fatal(err)
				}
			}
			switch mode {
			case "end-of-stream":
				if err := peer.CloseWrite(); err != nil {
					t.Fatal(err)
				}
			case "reset":
				if err := peer.SetLinger(0); err != nil {
					t.Fatal(err)
				}
				peer.Close()
			case "shutdown":
				client.Close()
				peer.Close()
			case "resumed":
				want := bytes.Join([][]byte{prefix, tail}, nil)
				got := make([]byte, len(want))
				reader.SetReadDeadline(time.Now().Add(time.Second))
				if _, err := io.ReadFull(reader, got[:3]); err != nil {
					t.Fatal(err)
				}
				select {
				case err := <-done:
					t.Fatalf("closed a live stalled relay: %v", err)
				case <-time.After(5100 * time.Millisecond):
				}
				reader.SetReadDeadline(time.Now().Add(time.Second))
				if _, err := io.ReadFull(reader, got[3:]); err != nil || !bytes.Equal(got, want) {
					t.Fatalf("resumed stream %q: %v", got, err)
				}
				// A healthy, fully idle connection must also survive the teardown bound.
				select {
				case err := <-done:
					t.Fatalf("closed an idle relay: %v", err)
				case <-time.After(5100 * time.Millisecond):
				}
				reader.SetWriteDeadline(time.Now().Add(time.Second))
				if _, err := reader.Write([]byte("ok")); err != nil {
					t.Fatal(err)
				}
				peer.SetReadDeadline(time.Now().Add(time.Second))
				if _, err := io.ReadFull(peer, got[:2]); err != nil || string(got[:2]) != "ok" {
					t.Fatalf("idle connection reply %q: %v", got[:2], err)
				}
				reader.Close()
			}
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("relay did not release its endpoints")
			}
			if _, err := client.Read(make([]byte, 1)); !errors.Is(err, net.ErrClosed) {
				t.Fatalf("accepted socket still open: %v", err)
			}
		})
	}
}
