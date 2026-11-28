package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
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
		ChannelHandlers: map[string]server.ChannelHandler{
			"session": func(_ *server.Server, _ *ssh.ServerConn, ch ssh.NewChannel, parent server.Context) {
				handleSessionChannel(parent, ch, account)
			},
		},
	}
	limitSSHAuthentication(srv, 30*time.Second)
	return srv.Serve(listener)
}

type guestTerminal struct {
	name          string
	master, slave *os.File
}

type terminalWindow struct{ Width, Height, PixelWidth, PixelHeight uint32 }

func (t *guestTerminal) resize(w terminalWindow) error {
	size := windowSize(w)
	return terminalControl(t.master, func(fd int) error {
		return unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, size)
	})
}

func (t *guestTerminal) close() {
	t.master.Close()
	t.slave.Close()
}

func allocateTerminal(payload []byte) (*guestTerminal, error) {
	var request struct {
		Term                                   string
		Width, Height, PixelWidth, PixelHeight uint32
		Modes                                  string
	}
	if err := ssh.Unmarshal(payload, &request); err != nil {
		return nil, err
	}
	master, slave, err := pty.Open()
	if err != nil {
		return nil, err
	}
	t := &guestTerminal{request.Term, master, slave}
	// pty.Open uses File.Fd, leaving the master blocking. Closing it must wake relay I/O.
	if err := terminalControl(master, func(fd int) error { return unix.SetNonblock(fd, true) }); err != nil {
		t.close()
		return nil, err
	}
	if err := t.resize(terminalWindow{request.Width, request.Height, request.PixelWidth, request.PixelHeight}); err != nil {
		t.close()
		return nil, err
	}
	return t, nil
}

func handleSessionChannel(parent context.Context, ch ssh.NewChannel, account guestconfig.Account) {
	session, requests, err := ch.Accept()
	if err != nil {
		return
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	var term *guestTerminal
	started := false
	defer func() {
		if !started && term != nil {
			term.close()
		}
	}()
	for req := range requests {
		ok := false
		switch req.Type {
		case "pty-req":
			if !started && term == nil {
				term, err = allocateTerminal(req.Payload)
				ok = err == nil
			}
		case "window-change":
			var size terminalWindow
			ok = term != nil && ssh.Unmarshal(req.Payload, &size) == nil && size.Width > 0 && size.Height > 0 && term.resize(size) == nil
		case "shell", "exec":
			if started {
				break
			}
			args := []string{"-l"}
			if req.Type == "exec" {
				var command struct{ Value string }
				if ssh.Unmarshal(req.Payload, &command) != nil {
					break
				}
				args = []string{"-c", command.Value}
			} else if len(req.Payload) != 0 {
				break
			}
			started = true
			req.Reply(true, nil)
			go serveSession(ctx, session, account, args, term)
			continue
		case "env":
			var pair struct{ Name, Value string }
			ok = !started && ssh.Unmarshal(req.Payload, &pair) == nil
		case "auth-agent-req@openssh.com":
			ok = true
		}
		req.Reply(ok, nil)
	}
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

func serveSession(ctx context.Context, session ssh.Channel, account guestconfig.Account, args []string, term *guestTerminal) {
	defer session.Close()
	cmd := guestShell(context.Background(), account, args...)
	var err error
	if term != nil {
		defer term.close()
		cmd.Env = append(cmd.Env, "TERM="+term.name)
		err = runTerminal(ctx, session, cmd, term)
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
				err = waitSession(ctx, cmd, nil)
			}
		}
	}
	status := uint32(0)
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() >= 0 {
			status = uint32(exit.ExitCode())
		} else {
			fmt.Fprintln(session.Stderr(), err)
			status = 1
		}
	}
	session.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{status}))
}

func runTerminal(ctx context.Context, session ssh.Channel, cmd *exec.Cmd, term *guestTerminal) error {
	master, slave := term.master, term.slave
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
	err := waitSession(ctx, cmd, master)
	// A descendant can retain the slave after the direct shell has exited.
	timer := time.NewTimer(cmd.WaitDelay)
	defer timer.Stop()
	select {
	case <-drained:
	case <-ctx.Done():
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

// A process group can outlive its leader. Pin each remaining member before
// checking its session so a recycled PID cannot receive the signal.
func killForeground(terminal *os.File, shell int) {
	_ = terminalControl(terminal, func(fd int) error {
		sid, err := unix.IoctlGetInt(fd, unix.TIOCGSID)
		if err != nil || sid != shell {
			return err
		}
		for range 3 {
			group, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP)
			if err != nil || group <= 0 || group == shell {
				return err
			}
			processes, err := os.ReadDir("/proc")
			if err != nil {
				return err
			}
			signaled := false
			for _, entry := range processes {
				pid, err := strconv.Atoi(entry.Name())
				if err != nil {
					continue
				}
				if pgid, _ := unix.Getpgid(pid); pgid != group {
					continue
				}
				handle, err := unix.PidfdOpen(pid, 0)
				if err != nil {
					continue
				}
				memberGroup, _ := unix.Getpgid(pid)
				memberSession, _ := unix.Getsid(pid)
				current, _ := unix.IoctlGetInt(fd, unix.TIOCGPGRP)
				if memberGroup == group && memberSession == shell && current == group {
					if unix.PidfdSendSignal(handle, unix.SIGKILL, nil, 0) == nil {
						signaled = true
					}
				}
				unix.Close(handle)
			}
			if !signaled {
				break
			}
		}
		return nil
	})
}

func waitSession(ctx context.Context, cmd *exec.Cmd, terminal *os.File) error {
	pid := cmd.Process.Pid
	stopped := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(stopped)
		if terminal != nil {
			killForeground(terminal, pid)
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

func windowSize(window terminalWindow) *unix.Winsize {
	height, width := window.Height, window.Width
	if height == 0 || height > 65535 {
		height = 24
	}
	if width == 0 || width > 65535 {
		width = 80
	}
	return &unix.Winsize{Row: uint16(height), Col: uint16(width)}
}
