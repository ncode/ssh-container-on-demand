package main

import (
	"bufio"
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"strings"
	"testing"
	"time"

	server "github.com/gliderlabs/ssh"
	"golang.org/x/crypto/ssh"
)

func TestSSHAuthenticationLifetime(t *testing.T) {
	newSigner := func() ssh.Signer {
		t.Helper()
		_, key, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		signer, err := ssh.NewSignerFromKey(key)
		if err != nil {
			t.Fatal(err)
		}
		return signer
	}
	host, allowed, denied := newSigner(), newSigner(), newSigner()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	const deadline = 250 * time.Millisecond
	srv := &server.Server{
		HostSigners: []server.Signer{host},
		PublicKeyHandler: func(_ server.Context, key server.PublicKey) bool {
			return server.KeysEqual(key, allowed.PublicKey())
		},
		Handler: func(s server.Session) { _, _ = s.Write([]byte("authenticated")) },
	}
	limitSSHAuthentication(srv, deadline)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	defer func() { srv.Close(); <-done }()
	addr := listener.Addr().String()
	t.Run("stalled exchange closes", func(t *testing.T) {
		conn, err := net.DialTimeout("tcp", addr, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
			t.Fatal(err)
		}
		reader := bufio.NewReader(conn)
		line, err := reader.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "SSH-") {
			t.Fatalf("banner = %q, %v", line, err)
		}
		if _, err := reader.ReadByte(); err == nil {
			t.Fatal("stalled transport remained open")
		} else if timeout, ok := err.(net.Error); ok && timeout.Timeout() {
			t.Fatalf("server failed to close stalled transport: %v", err)
		}
	})
	config := func(key ssh.Signer) *ssh.ClientConfig {
		return &ssh.ClientConfig{
			User: "shell", Auth: []ssh.AuthMethod{ssh.PublicKeys(key)},
			HostKeyCallback: ssh.FixedHostKey(host.PublicKey()), Timeout: time.Second,
		}
	}
	t.Run("wrong key denied", func(t *testing.T) {
		client, err := ssh.Dial("tcp", addr, config(denied))
		if err == nil {
			client.Close()
			t.Fatal("wrong key authenticated")
		}
	})
	t.Run("authenticated transport can idle", func(t *testing.T) {
		client, err := ssh.Dial("tcp", addr, config(allowed))
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		<-time.After(2 * deadline)
		session, err := client.NewSession()
		if err != nil {
			t.Fatal(err)
		}
		if result, err := session.Output("probe"); err != nil || string(result) != "authenticated" {
			t.Fatalf("command output = %q, %v", result, err)
		}
	})
}
