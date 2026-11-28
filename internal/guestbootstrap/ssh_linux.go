package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/creack/pty"
	server "github.com/gliderlabs/ssh"
	"github.com/mdlayher/vsock"
	"github.com/ncode/ssh-container-on-demand/internal/guestconfig"
	"golang.org/x/crypto/ssh"
	"golang.org/x/sys/unix"
)

func serveSSH(account guestconfig.Account) error {
	authorized, err := os.ReadFile("/authorized_key")
	if err != nil {
		return err
	}
	key, _, options, rest, err := ssh.ParseAuthorizedKey(authorized)
	if err != nil || len(options) != 0 || len(rest) != 0 {
		return errors.New("invalid authorized SSH key")
	}
	hostKey, err := os.ReadFile("/host_key")
	if err != nil {
		return err
	}
	signer, err := ssh.ParsePrivateKey(hostKey)
	if err != nil {
		return err
	}
	listener, err := vsock.ListenContextID(unix.VMADDR_CID_ANY, 22, nil)
	if err != nil {
		return err
	}
	defer listener.Close()
	srv := &server.Server{
		HostSigners: []server.Signer{signer},
		PublicKeyHandler: func(ctx server.Context, provided server.PublicKey) bool {
			return ctx.User() == account.Username && server.KeysEqual(key, provided)
		},
		Handler: func(session server.Session) { serveSession(session, account) },
		ChannelHandlers: map[string]server.ChannelHandler{
			"session": handleSessionChannel,
		},
	}
	limitSSHAuthentication(srv, 30*time.Second)
	return srv.Serve(listener)
}

type sessionContext struct {
	server.Context
	lifetime context.Context
}

func (c sessionContext) Done() <-chan struct{} { return c.lifetime.Done() }
func (c sessionContext) Err() error            { return c.lifetime.Err() }

func handleSessionChannel(srv *server.Server, conn *ssh.ServerConn, channel ssh.NewChannel, parent server.Context) {
	lifetime, cancel := context.WithCancel(parent)
	defer cancel()
	server.DefaultSessionHandler(srv, conn, channel, sessionContext{Context: parent, lifetime: lifetime})
}

func guestShell(ctx context.Context, account guestconfig.Account, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "/bin/sh", args...)
	cmd.Dir = account.Home()
	cmd.Env = []string{"HOME=" + cmd.Dir, "USER=" + account.Username, "LOGNAME=" + account.Username, "PATH=/usr/local/bin:/usr/bin:/bin"}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Chroot:     guestRoot,
		Credential: &syscall.Credential{Uid: uint32(account.UID), Gid: uint32(account.UID)},
		Setsid:     true,
	}
	cmd.WaitDelay = time.Second
	return cmd
}

func serveSession(session server.Session, account guestconfig.Account) {
	args := []string{"-l"}
	if command := session.RawCommand(); command != "" {
		args = []string{"-c", command}
	}
	cmd := guestShell(context.Background(), account, args...)
	term, windows, hasPTY := session.Pty()
	var err error
	if hasPTY {
		cmd.Env = append(cmd.Env, "TERM="+term.Term)
		err = runTerminal(session, cmd, term.Window, windows)
	} else {
		cmd.Stdout, cmd.Stderr = session, session.Stderr()
		var input io.WriteCloser
		input, err = cmd.StdinPipe()
		if err == nil {
			defer input.Close()
			err = cmd.Start()
			if err == nil {
				go func() {
					_, _ = io.Copy(input, session)
					input.Close()
				}()
				err = waitSession(session.Context(), cmd, nil)
			}
		}
	}
	if err == nil {
		_ = session.Exit(0)
		return
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() >= 0 {
		_ = session.Exit(exit.ExitCode())
		return
	}
	fmt.Fprintln(session.Stderr(), err)
	_ = session.Exit(1)
}

func runTerminal(session server.Session, cmd *exec.Cmd, initial server.Window, windows <-chan server.Window) error {
	master, slave, err := pty.Open()
	if err != nil {
		return err
	}
	defer master.Close()
	defer slave.Close()
	// pty.Open uses File.Fd during setup, which leaves the master blocking.
	// Restore nonblocking mode so closing it wakes both copy directions.
	if err := terminalControl(master, func(fd int) error { return unix.SetNonblock(fd, true) }); err != nil {
		return err
	}
	resize := func(window server.Window) error {
		return terminalControl(master, func(fd int) error {
			return unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, windowSize(window))
		})
	}
	if err := resize(initial); err != nil {
		return err
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr.Setctty = true
	if err := cmd.Start(); err != nil {
		return err
	}
	slave.Close()
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		_, _ = io.Copy(session, master)
	}()
	go io.Copy(master, session)
	go func() {
		for {
			select {
			case window, ok := <-windows:
				if !ok {
					return
				}
				_ = resize(window)
			case <-session.Context().Done():
				return
			}
		}
	}()
	err = waitSession(session.Context(), cmd, master)
	// A descendant can retain the slave after the direct shell has exited.
	timer := time.NewTimer(cmd.WaitDelay)
	defer timer.Stop()
	select {
	case <-drained:
	case <-session.Context().Done():
	case <-timer.C:
	}
	return err
}

func terminalControl(terminal *os.File, operation func(int) error) error {
	raw, err := terminal.SyscallConn()
	if err != nil {
		return err
	}
	var ioctlErr error
	if err := raw.Control(func(fd uintptr) { ioctlErr = operation(int(fd)) }); err != nil {
		return err
	}
	return ioctlErr
}

func waitSession(ctx context.Context, cmd *exec.Cmd, terminal *os.File) error {
	pid := cmd.Process.Pid
	stopped := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(stopped)
		if terminal != nil {
			_ = terminalControl(terminal, func(fd int) error {
				group, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP)
				if err == nil && group > 0 && group != pid {
					if sid, err := unix.Getsid(group); err == nil && sid == pid {
						return unix.Kill(-group, unix.SIGKILL)
					}
				}
				return err
			})
		}
		_ = unix.Kill(-pid, unix.SIGKILL)
	})
	// Observe exit without releasing the process-group ID until signaling is done.
	var info unix.Siginfo
	err := unix.Waitid(unix.P_PID, pid, &info, unix.WEXITED|unix.WNOWAIT, nil)
	for errors.Is(err, unix.EINTR) {
		err = unix.Waitid(unix.P_PID, pid, &info, unix.WEXITED|unix.WNOWAIT, nil)
	}
	if !stop() {
		<-stopped
	}
	waitErr := cmd.Wait()
	if waitErr == exec.ErrWaitDelay && cmd.ProcessState.Success() {
		// A descendant holding an output pipe cannot change the direct child's status.
		waitErr = nil
	}
	return errors.Join(err, waitErr)
}

func windowSize(window server.Window) *unix.Winsize {
	height, width := window.Height, window.Width
	if height <= 0 || height > 65535 {
		height = 24
	}
	if width <= 0 || width > 65535 {
		width = 80
	}
	return &unix.Winsize{Row: uint16(height), Col: uint16(width)}
}
