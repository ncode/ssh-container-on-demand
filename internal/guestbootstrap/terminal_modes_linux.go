package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"

	"golang.org/x/crypto/ssh"
	"golang.org/x/sys/unix"
)

var controlChars = map[byte]int{
	ssh.VINTR: unix.VINTR, ssh.VQUIT: unix.VQUIT, ssh.VERASE: unix.VERASE,
	ssh.VKILL: unix.VKILL, ssh.VEOF: unix.VEOF, ssh.VEOL: unix.VEOL, ssh.VEOL2: unix.VEOL2,
	ssh.VSTART: unix.VSTART, ssh.VSTOP: unix.VSTOP, ssh.VSUSP: unix.VSUSP,
	ssh.VREPRINT: unix.VREPRINT, ssh.VWERASE: unix.VWERASE, ssh.VLNEXT: unix.VLNEXT,
	ssh.VSWTCH: unix.VSWTC, ssh.VDISCARD: unix.VDISCARD,
}

// RFC 4254 opcodes are contiguous within each of these three flag groups.
var inputFlags = [...]uint32{unix.IGNPAR, unix.PARMRK, unix.INPCK, unix.ISTRIP, unix.INLCR, unix.IGNCR, unix.ICRNL, unix.IUCLC, unix.IXON, unix.IXANY, unix.IXOFF, unix.IMAXBEL, unix.IUTF8}
var localFlags = [...]uint32{unix.ISIG, unix.ICANON, unix.XCASE, unix.ECHO, unix.ECHOE, unix.ECHOK, unix.ECHONL, unix.NOFLSH, unix.TOSTOP, unix.IEXTEN, unix.ECHOCTL, unix.ECHOKE, unix.PENDIN}
var outputFlags = [...]uint32{unix.OPOST, unix.OLCUC, unix.ONLCR, unix.OCRNL, unix.ONOCR, unix.ONLRET}

func applyTerminalModes(slave *os.File, modes string) error {
	if modes == "" || modes[0] == 0 {
		return nil
	}
	return terminalControl(slave, func(fd int) error {
		attr, err := unix.IoctlGetTermios(fd, unix.TCGETS2)
		if err != nil {
			return err
		}
		data := []byte(modes)
		for len(data) > 0 {
			op := data[0]
			if op == 0 || op >= 160 {
				return unix.IoctlSetTermios(fd, unix.TCSETS2, attr)
			}
			if len(data) < 5 {
				return errors.New("truncated SSH terminal mode")
			}
			value := binary.BigEndian.Uint32(data[1:5])
			if err := setTerminalMode(attr, op, value); err != nil {
				return err
			}
			data = data[5:]
		}
		return errors.New("unterminated SSH terminal modes")
	})
}

func setTerminalMode(attr *unix.Termios, op byte, value uint32) error {
	if index, ok := controlChars[op]; ok {
		if value > 255 {
			return fmt.Errorf("invalid control character for terminal mode %d", op)
		}
		if value == 255 {
			value = 0
		} // Linux uses NUL to disable a special character.
		attr.Cc[index] = byte(value)
		return nil
	}
	var field *uint32
	var mask uint32
	switch {
	case op >= ssh.IGNPAR && op <= ssh.IUTF8:
		field, mask = &attr.Iflag, inputFlags[op-ssh.IGNPAR]
	case op >= ssh.ISIG && op <= ssh.PENDIN:
		field, mask = &attr.Lflag, localFlags[op-ssh.ISIG]
	case op >= ssh.OPOST && op <= ssh.ONLRET:
		field, mask = &attr.Oflag, outputFlags[op-ssh.OPOST]
	case op == ssh.PARODD:
		field, mask = &attr.Cflag, unix.PARODD
	case op == ssh.TTY_OP_ISPEED:
		attr.Cflag = attr.Cflag&^unix.CIBAUD | unix.BOTHER<<unix.IBSHIFT
		attr.Ispeed = value
		return nil
	case op == ssh.TTY_OP_OSPEED:
		attr.Cflag = attr.Cflag&^unix.CBAUD | unix.BOTHER
		attr.Ospeed = value
		return nil
	default:
		// Linux PTYs fix character size and parity enable. Other unknown modes are skippable.
		return nil
	}
	if value == 0 {
		*field &^= mask
	} else {
		*field |= mask
	}
	return nil
}
