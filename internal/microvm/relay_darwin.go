package microvm

import (
	"io"

	"golang.org/x/sys/unix"
)

func checkTCPPeer(fd int) error {
	info, err := unix.GetsockoptTCPConnectionInfo(fd, unix.IPPROTO_TCP, unix.TCP_CONNECTION_INFO)
	if err != nil {
		return err
	}
	const established = 4 // TCPS_ESTABLISHED in <netinet/tcp_fsm.h>.
	if info.State != established {
		return io.EOF
	}
	return nil
}
