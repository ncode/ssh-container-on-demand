package microvm

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

type linuxCgroupFS struct{ fs.FS }

func (linuxCgroupFS) openGroup(mountID, dir, name string) (fs.File, error) {
	parent, err := unix.Open(dir, unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		if name != "." && errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("cgroup directory unavailable: %s", dir)
		}
		return nil, err
	}
	if err := verifyCgroupMount(parent, mountID); err != nil {
		unix.Close(parent)
		return nil, err
	}
	if name == "." {
		return os.NewFile(uintptr(parent), dir), nil
	}
	defer unix.Close(parent)
	fd, err := unix.Openat(parent, name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	if err := verifyCgroupMount(fd, mountID); err != nil {
		unix.Close(fd)
		return nil, err
	}
	return os.NewFile(uintptr(fd), name), nil
}

func verifyCgroupMount(fd int, want string) error {
	data, err := os.ReadFile("/proc/self/fdinfo/" + strconv.Itoa(fd))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return errors.New("cgroup descriptor mount identity unavailable")
		}
		return err
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if id, ok := strings.CutPrefix(line, "mnt_id:"); ok {
			if strings.TrimSpace(id) == want {
				return nil
			}
			return errors.New("cgroup path is covered by another mount")
		}
	}
	return errors.New("cgroup descriptor has no mount identity")
}
