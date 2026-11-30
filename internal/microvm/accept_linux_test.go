package microvm

import (
	"errors"
	"net"
	"os"
	"syscall"
	"testing"
)

type pendingErrorListener struct {
	net.Listener
	pending []syscall.Errno
}

func (l *pendingErrorListener) Accept() (net.Conn, error) {
	if len(l.pending) == 0 {
		return nil, syscall.EBADF
	}
	err := l.pending[0]
	l.pending = l.pending[1:]
	return nil, &net.OpError{Op: "accept", Err: os.NewSyscallError("accept4", err)}
}
func (*pendingErrorListener) Close() error { return nil }

func TestLinuxPendingAcceptErrors(t *testing.T) {
	for _, errno := range []syscall.Errno{syscall.ENETDOWN, syscall.EPROTO, syscall.ENOPROTOOPT, syscall.EHOSTDOWN, syscall.ENONET, syscall.EHOSTUNREACH, syscall.EOPNOTSUPP, syscall.ENETUNREACH} {
		t.Run(errno.Error(), func(t *testing.T) {
			ln := &pendingErrorListener{pending: []syscall.Errno{errno}}
			if err := (&Server{maxConnections: 1}).Serve(t.Context(), ln); !errors.Is(err, syscall.EBADF) {
				t.Errorf("listener stopped before permanent error: %v", err)
			}
		})
	}
}
