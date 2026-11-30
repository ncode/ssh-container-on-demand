package main

import (
	"errors"
	"net"
	"time"

	server "github.com/gliderlabs/ssh"
	"golang.org/x/crypto/ssh"
)

type authTimerKey struct{}

type authConn struct {
	net.Conn
	timer *time.Timer
}

func (c *authConn) Close() error {
	c.timer.Stop()
	return c.Conn.Close()
}

func limitSSHAuthentication(srv *server.Server, timeout time.Duration) {
	srv.ConnCallback = func(ctx server.Context, conn net.Conn) net.Conn {
		timer := time.AfterFunc(timeout, func() { _ = conn.Close() })
		ctx.SetValue(authTimerKey{}, timer)
		return &authConn{Conn: conn, timer: timer}
	}
	srv.ServerConfigCallback = func(ctx server.Context) *ssh.ServerConfig {
		return &ssh.ServerConfig{
			VerifiedPublicKeyCallback: func(_ ssh.ConnMetadata, _ ssh.PublicKey, perms *ssh.Permissions, _ string) (*ssh.Permissions, error) {
				timer, ok := ctx.Value(authTimerKey{}).(*time.Timer)
				if !ok || !timer.Stop() {
					return nil, errors.New("SSH authentication deadline exceeded")
				}
				return perms, nil
			},
		}
	}
}
