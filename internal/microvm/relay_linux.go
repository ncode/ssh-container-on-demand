package microvm

import (
	"io"

	"golang.org/x/sys/unix"
)

func checkTCPPeer(fd int) error {
	info, err := unix.GetsockoptTCPInfo(fd, unix.IPPROTO_TCP, unix.TCP_INFO)
	if err != nil {
		return err
	}
	if info.State != unix.BPF_TCP_ESTABLISHED {
		return io.EOF
	}
	return nil
}
