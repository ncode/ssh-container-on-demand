//go:build linux || (darwin && cgo)

package microvm

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

func dialCloudVSock(ctx context.Context, dialer *net.Dialer, socket string) (net.Conn, error) {
	conn, err := dialer.DialContext(ctx, "unix", socket)
	if err != nil {
		return nil, err
	}
	reader, err := negotiateCloudVSock(ctx, conn, dialer.Timeout)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return &readerConn{Conn: conn, reader: reader}, nil
}

func negotiateCloudVSock(ctx context.Context, conn net.Conn, timeout time.Duration) (*bufio.Reader, error) {
	deadline := time.Now().Add(timeout)
	if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
		deadline = limit
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return nil, err
	}
	if _, err := io.WriteString(conn, "CONNECT 22\n"); err != nil {
		return nil, err
	}
	reader := bufio.NewReaderSize(conn, 64)
	line, err := reader.ReadSlice('\n')
	if err != nil {
		return nil, fmt.Errorf("read Cloud Hypervisor vsock acknowledgement: %w", err)
	}
	port, ok := strings.CutPrefix(strings.TrimSuffix(string(line), "\n"), "OK ")
	number, err := strconv.ParseUint(port, 10, 32)
	if !ok || err != nil || number == 0 {
		return nil, errors.New("invalid Cloud Hypervisor vsock acknowledgement")
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		return nil, err
	}
	return reader, nil
}
