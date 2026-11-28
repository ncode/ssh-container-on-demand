//go:build linux || (darwin && cgo)

package microvm

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"syscall"

	"github.com/ncode/ssh-container-on-demand/internal/guestconfig"
	"golang.org/x/crypto/ssh"
)

//go:embed assets/bootstrap
var bootstrap []byte

func PrepareInitramfs(ctx context.Context, keyPath string, account guestconfig.Account) (*os.File, error) {
	if keyPath == "" {
		return nil, errors.New("set microvm.ssh_public_key to an OpenSSH public key file")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	contents, err := readPublicKeyFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("microvm.ssh_public_key: %w", err)
	}
	key, _, options, rest, err := ssh.ParseAuthorizedKey(contents)
	if err != nil || len(options) != 0 || len(bytes.TrimSpace(rest)) != 0 {
		return nil, errors.New("microvm.ssh_public_key must contain one OpenSSH public key without options")
	}
	if len(bootstrap) == 0 {
		return nil, errors.New("guest bootstrap is not embedded; build the service with make")
	}
	cache, err := cachePath()
	if err != nil {
		return nil, err
	}
	hostKey, err := stableHostKey(ctx, cache)
	if err != nil {
		return nil, err
	}
	signer, err := ssh.ParsePrivateKey(hostKey)
	if err != nil {
		return nil, err
	}
	log.Printf("SSH host key fingerprint: %s", ssh.FingerprintSHA256(signer.PublicKey()))
	accountData, err := json.Marshal(account)
	if err != nil {
		return nil, err
	}
	var archive bytes.Buffer
	appendCPIO(&archive, "init", 0100755, bootstrap)
	appendCPIO(&archive, "authorized_key", 0100400, ssh.MarshalAuthorizedKey(key))
	appendCPIO(&archive, "host_key", 0100400, hostKey)
	appendCPIO(&archive, "guest_account", 0100400, accountData)
	appendCPIO(&archive, "TRAILER!!!", 0, nil)
	return anonymousArchive(&archive)
}

func readPublicKeyFile(path string) ([]byte, error) {
	const limit = 64 << 10
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("expected a regular public-key file")
	}
	if info.Size() > limit {
		return nil, errors.New("public key exceeds 64 KiB")
	}
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if len(b) > limit {
		return nil, errors.New("public key exceeds 64 KiB")
	}
	return b, err
}

// Open the read-only handle and unlink the empty file before writing private bytes.
func anonymousArchive(src io.Reader) (*os.File, error) {
	writer, err := os.CreateTemp("", "sshvm-initramfs-*")
	if err != nil {
		return nil, err
	}
	reader, err := os.Open(writer.Name())
	unlinkErr := os.Remove(writer.Name())
	if err != nil || unlinkErr != nil {
		writer.Close()
		if reader != nil {
			reader.Close()
		}
		return nil, errors.Join(err, unlinkErr)
	}
	_, writeErr := io.Copy(writer, src)
	if err := errors.Join(writeErr, writer.Close()); err != nil {
		reader.Close()
		return nil, err
	}
	return reader, nil
}

func appendCPIO(archive *bytes.Buffer, name string, mode int, data []byte) {
	archive.WriteString("070701")
	for _, value := range []int{0, mode, 0, 0, 1, 0, len(data), 0, 0, 0, 0, len(name) + 1, 0} {
		fmt.Fprintf(archive, "%08x", value)
	}
	archive.WriteString(name)
	archive.WriteByte(0)
	for archive.Len()%4 != 0 {
		archive.WriteByte(0)
	}
	archive.Write(data)
	for archive.Len()%4 != 0 {
		archive.WriteByte(0)
	}
}
