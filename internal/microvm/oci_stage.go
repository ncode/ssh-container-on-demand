//go:build linux || (darwin && cgo)

package microvm

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	v1 "github.com/google/go-containerregistry/pkg/v1"
	"golang.org/x/sys/unix"
)

const stagePrefix = ".rootfs-stage-v1-"

var stageNamePattern = regexp.MustCompile("^" + regexp.QuoteMeta(stagePrefix) + `(rootfs-v3-(sha256-[0-9a-f]{64}|sha512-[0-9a-f]{128})\.tar)\.[A-Z2-7]{26,}(\.([0-9]+))?$`)

type exportStage struct {
	dir, file       *os.File
	name, canonical string
}

func flock(f *os.File, how int) error {
	for {
		err := unix.Flock(int(f.Fd()), how)
		if !errors.Is(err, unix.EINTR) {
			return err
		}
	}
}

// A suspended coordinator must not extend the caller's startup or shutdown deadline.
func lockCache(ctx context.Context, dir *os.File) error {
	for {
		err := flock(dir, unix.LOCK_EX|unix.LOCK_NB)
		if !errors.Is(err, unix.EWOULDBLOCK) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func readOnlyCache(err error) bool {
	return errors.Is(err, os.ErrPermission) || errors.Is(err, unix.EROFS)
}

// The cache directory serializes registration and removal. Each staging inode
// is its own lease, held independently throughout the export. Wait outside the
// directory lock so other digests and the active exporter can make progress.
func registerExport(ctx context.Context, dir *os.File, canonical string, hit bool) (*exportStage, error) {
	for {
		stage, active, err := tryRegisterExport(ctx, dir, canonical, hit)
		if active == nil {
			return stage, err
		}
		err = lockCache(ctx, active)
		active.Close()
		if err != nil {
			return nil, err
		}
		if _, err := dir.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
	}
}

func tryRegisterExport(ctx context.Context, dir *os.File, canonical string, hit bool) (*exportStage, *os.File, error) {
	fd := int(dir.Fd())
	if hit {
		if err := unix.Faccessat(fd, ".", unix.W_OK, 0); err != nil {
			if readOnlyCache(err) {
				return nil, nil, nil
			}
			return nil, nil, err
		}
	}
	if err := lockCache(ctx, dir); err != nil {
		if hit && readOnlyCache(err) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	defer flock(dir, unix.LOCK_UN)
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return nil, nil, err
	}
	var active *os.File
	for _, entry := range entries {
		m := stageNamePattern.FindStringSubmatch(entry.Name())
		if m == nil || !entry.Type().IsRegular() {
			continue
		}
		lease, err := reclaimExport(dir, entry.Name(), m[1], m[4], !hit && active == nil && m[1] == canonical)
		if err != nil {
			if hit && readOnlyCache(err) {
				continue
			}
			if active != nil {
				active.Close()
			}
			return nil, nil, err
		}
		if lease != nil {
			active = lease
		}
	}
	if !hit {
		// Another exporter can publish between the original lookup and this scan.
		hit, err = cachedArchive(filepath.Join(dir.Name(), canonical))
	}
	if err != nil || hit {
		if active != nil {
			active.Close()
		}
		return nil, nil, err
	}
	if active != nil {
		return nil, active, nil
	}
	name := stagePrefix + canonical + "." + rand.Text()
	filefd, err := unix.Openat(fd, name, unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC, 0600)
	if err != nil {
		return nil, nil, err
	}
	file := os.NewFile(uintptr(filefd), name)
	if err := flock(file, unix.LOCK_EX); err != nil {
		file.Close()
		return nil, nil, errors.Join(err, unix.Unlinkat(fd, name, 0))
	}
	var st unix.Stat_t
	err = unix.Fstat(filefd, &st)
	registered := name + "." + strconv.FormatUint(uint64(st.Ino), 10)
	if err == nil {
		err = renameNoReplace(fd, name, registered)
	}
	if err != nil {
		file.Close()
		return nil, nil, errors.Join(err, unix.Unlinkat(fd, name, 0))
	}
	return &exportStage{dir: dir, file: file, name: registered, canonical: canonical}, nil, nil
}

func reclaimExport(dir *os.File, name, canonical, inode string, wait bool) (*os.File, error) {
	fd := int(dir.Fd())
	var st unix.Stat_t
	if err := unix.Fstatat(fd, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return nil, err
	}
	if !stageFile(&st) {
		return nil, nil
	}
	n, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(n), name)
	stage := exportStage{dir: dir, file: file, name: name, canonical: canonical}
	err = stage.reclaim(st, inode)
	if errors.Is(err, unix.EWOULDBLOCK) {
		if wait && inode != "" {
			return file, nil
		}
		err = nil
	}
	file.Close()
	return nil, err
}

func (s *exportStage) reclaim(scanned unix.Stat_t, inode string) error {
	var lease unix.Stat_t
	if err := unix.Fstat(int(s.file.Fd()), &lease); err != nil {
		return err
	}
	if lease.Dev != scanned.Dev || lease.Ino != scanned.Ino || !stageFile(&lease) {
		return nil
	}
	if inode == "" {
		// A crash before registration leaves an empty, single-name creation.
		if lease.Size != 0 || lease.Nlink != 1 || lease.Mode&07777 != 0600 {
			return nil
		}
	} else if inode != strconv.FormatUint(uint64(lease.Ino), 10) {
		return nil
	}
	if err := flock(s.file, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return err
	}
	return s.unlink()
}

func stageFile(st *unix.Stat_t) bool {
	return st.Mode&unix.S_IFMT == unix.S_IFREG && st.Uid == uint32(os.Geteuid()) &&
		(st.Mode&07777 == 0600 || st.Mode&07777 == 0400)
}

func (s *exportStage) unlink() error {
	fd := int(s.dir.Fd())
	var lease, current unix.Stat_t
	if err := unix.Fstat(int(s.file.Fd()), &lease); err != nil {
		return err
	}
	if err := unix.Fstatat(fd, s.name, &current, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !stageFile(&current) || lease.Dev != current.Dev || lease.Ino != current.Ino {
		return nil
	}
	switch current.Nlink {
	case 1:
	case 2:
		var published unix.Stat_t
		if err := unix.Fstatat(fd, s.canonical, &published, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if published.Dev != lease.Dev || published.Ino != lease.Ino {
			return nil
		}
	default:
		return nil
	}
	return unix.Unlinkat(fd, s.name, 0)
}

func (s *exportStage) release(ctx context.Context) error {
	defer s.file.Close()
	if err := lockCache(ctx, s.dir); err != nil {
		return err
	}
	defer flock(s.dir, unix.LOCK_UN)
	return s.unlink()
}

func (s *exportStage) write(ctx context.Context, img v1.Image) error {
	// Close the writer and check its result before exposing the archive.
	fd, err := unix.FcntlInt(s.file.Fd(), unix.F_DUPFD_CLOEXEC, 0)
	if err != nil {
		return err
	}
	out := os.NewFile(uintptr(fd), s.name)
	if err := errors.Join(exportRootFS(ctx, img, out), out.Close()); err != nil {
		return err
	}
	return s.file.Chmod(0400)
}

func (s *exportStage) publish(ctx context.Context, syncFile func(*os.File) error) error {
	if err := syncFile(s.file); err != nil {
		return fmt.Errorf("sync completed OCI archive: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	fd := int(s.dir.Fd())
	var held, current unix.Stat_t
	if err := unix.Fstat(int(s.file.Fd()), &held); err != nil {
		return err
	}
	if err := unix.Fstatat(fd, s.name, &current, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return err
	}
	if held.Dev != current.Dev || held.Ino != current.Ino || !stageFile(&current) || current.Nlink != 1 || current.Size <= 0 || current.Size > maxRootFSBytes || current.Size%512 != 0 {
		return errors.New("invalid OCI staging file at publication")
	}
	if err := unix.Linkat(fd, s.name, fd, s.canonical, 0); err != nil {
		if !os.IsExist(err) {
			return err
		}
		ok, err := cachedArchive(filepath.Join(s.dir.Name(), s.canonical))
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("published OCI archive disappeared")
		}
	}
	if err := syncFile(s.dir); err != nil {
		return fmt.Errorf("sync OCI cache directory: %w", err)
	}
	return nil
}
