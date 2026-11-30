//go:build linux || (darwin && cgo)

package microvm

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/crypto/ssh"
	"golang.org/x/sys/unix"
)

const canonicalKey = "ssh_host_ed25519_key"
const pendingKey = ".ssh_host_ed25519_key.pending"

var errInvalidHostKey = errors.New("invalid cached SSH host key")

func privateKeyFile(path string, flags int, singleName bool) (*os.File, error) {
	f, err := os.OpenFile(path, flags|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err == nil {
		st := info.Sys().(*syscall.Stat_t)
		if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || st.Uid != uint32(os.Geteuid()) || singleName && st.Nlink != 1 {
			err = errors.New("cached SSH host key entries must be private regular files owned by the service user")
		}
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func readHostKey(path string, singleName bool) ([]byte, error) {
	f, err := privateKeyFile(path, os.O_RDONLY, singleName)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	const limit = 64 << 10
	key, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if len(key) > limit {
		return nil, errInvalidHostKey
	}
	key = bytes.TrimSpace(key)
	// pem.Decode skips malformed leading blocks when a later block is valid.
	if !bytes.HasPrefix(key, []byte("-----BEGIN ")) || bytes.Contains(key, []byte("\n-----BEGIN ")) {
		return nil, errInvalidHostKey
	}
	block, rest := pem.Decode(key)
	if block == nil || len(rest) != 0 {
		return nil, errInvalidHostKey
	}
	key = pem.EncodeToMemory(block)
	if _, err := ssh.ParsePrivateKey(key); err != nil {
		return nil, errInvalidHostKey
	}
	return key, nil
}

func generateHostKey(w io.Writer) error {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	block, err := ssh.MarshalPrivateKey(private, "ssh-container-on-demand")
	if err != nil {
		return err
	}
	return pem.Encode(w, block)
}

func stableHostKey(ctx context.Context, cache string) ([]byte, error) {
	key, err := readHostKey(filepath.Join(cache, canonicalKey), false)
	if err == nil {
		_, err = os.Lstat(filepath.Join(cache, pendingKey))
		if os.IsNotExist(err) {
			return key, nil
		}
		if err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	// Creation and pending recovery must observe the winner under the lock.
	return publishHostKey(ctx, cache, generateHostKey)
}

func publishHostKey(ctx context.Context, cache string, generate func(io.Writer) error) ([]byte, error) {
	return publishHostKeyWithSync(ctx, cache, generate, (*os.File).Sync)
}

func publishHostKeyWithSync(ctx context.Context, cache string, generate func(io.Writer) error, syncFile func(*os.File) error) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path, pending := filepath.Join(cache, canonicalKey), filepath.Join(cache, pendingKey)
	lock, err := privateKeyFile(filepath.Join(cache, ".host-key.lock"), os.O_CREATE|os.O_RDWR, true)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	if err := lockCache(ctx, lock); err != nil {
		return nil, fmt.Errorf("lock host key cache: %w", err)
	}
	// Acquisition and cancellation can race. Mutate only after this check.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	canonical, err := readHostKey(path, false)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	_, pendingErr := readHostKey(pending, true)
	if pendingErr != nil && !os.IsNotExist(pendingErr) && !errors.Is(pendingErr, errInvalidHostKey) {
		return nil, pendingErr
	}
	if !os.IsNotExist(pendingErr) && (canonical != nil || pendingErr != nil) {
		if err := os.Remove(pending); err != nil {
			return nil, err
		}
	}
	if canonical != nil {
		return canonical, nil
	}
	if pendingErr != nil {
		f, err := privateKeyFile(pending, os.O_CREATE|os.O_EXCL|os.O_WRONLY, true)
		if err != nil {
			return nil, err
		}
		if err := errors.Join(generate(f), f.Close()); err != nil {
			return nil, errors.Join(err, os.Remove(pending))
		}
		if _, err := readHostKey(pending, true); err != nil {
			return nil, err
		}
	}
	// Persist the recovery name before exposing the canonical name to lock-free readers.
	candidate, err := privateKeyFile(pending, os.O_RDONLY, true)
	if err != nil {
		return nil, err
	}
	if err := errors.Join(syncFile(candidate), candidate.Close()); err != nil {
		return nil, fmt.Errorf("sync SSH host key candidate: %w", err)
	}
	dir, err := os.Open(cache)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	if err := syncFile(dir); err != nil {
		return nil, fmt.Errorf("sync SSH host key recovery entry: %w", err)
	}
	if err := renameNoReplace(unix.AT_FDCWD, pending, path); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("publish SSH host key: %w", err)
		}
		winner, err := readHostKey(path, false)
		if err != nil {
			return nil, err
		}
		if err := os.Remove(pending); err != nil {
			return nil, err
		}
		if err := syncFile(dir); err != nil {
			return nil, fmt.Errorf("sync SSH host key directory: %w", err)
		}
		return winner, nil
	}
	if err := syncFile(dir); err != nil {
		return nil, fmt.Errorf("sync SSH host key directory: %w", err)
	}
	return readHostKey(path, false)
}
