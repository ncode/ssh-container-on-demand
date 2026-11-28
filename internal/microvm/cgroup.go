package microvm

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
)

// cgroupMemory considers hard limits visible in the process's mount namespace.
func cgroupMemory(root fs.FS, physical uint64) (uint64, string, error) {
	for range 2 {
		groups, err := fs.ReadFile(root, "proc/self/cgroup")
		if errors.Is(err, fs.ErrNotExist) {
			// Kernels built without cgroups omit both the membership file and the filesystem types.
			formats, readErr := fs.ReadFile(root, "proc/filesystems")
			if readErr != nil {
				return 0, "", readErr
			}
			types := strings.Fields(string(formats))
			if slices.Contains(types, "proc") && !slices.Contains(types, "cgroup") && !slices.Contains(types, "cgroup2") {
				return physical, "physical RAM", nil
			}
		}
		if err != nil {
			return 0, "", err
		}
		capacity, source, limitErr := memoryFromGroups(root, physical, groups)
		current, err := fs.ReadFile(root, "proc/self/cgroup")
		if err != nil {
			return 0, "", err
		}
		if bytes.Equal(groups, current) {
			return capacity, source, limitErr
		}
	}
	return 0, "", errors.New("process cgroup membership changed during memory discovery")
}

func memoryFromGroups(root fs.FS, physical uint64, groups []byte) (uint64, string, error) {
	read := func(file string) (string, error) {
		data, err := fs.ReadFile(root, strings.TrimPrefix(file, "/"))
		return strings.TrimSpace(string(data)), err
	}
	member, kind := "", ""
	for line := range strings.SplitSeq(string(groups), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 || !path.IsAbs(parts[2]) {
			return 0, "", fmt.Errorf("invalid process cgroup membership")
		}
		if slices.Contains(strings.Split(parts[1], ","), "memory") {
			member, kind = parts[2], "cgroup"
			break
		}
		if parts[0] == "0" && parts[1] == "" {
			member, kind = parts[2], "cgroup2"
		}
	}
	cap, source := physical, "physical RAM"
	if kind == "" {
		return cap, source, nil
	}
	mounts, err := fs.ReadFile(root, "proc/self/mountinfo")
	if err != nil {
		return 0, "", err
	}
	views, err := governingCgroups(root, string(mounts), kind, member)
	if err != nil {
		return 0, "", err
	}
	apply := func(value, label string) error {
		n, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		if n < cap {
			cap, source = n, label
		}
		return nil
	}
	for _, view := range views {
		dir, mountRoot, mountPoint := view.dir, view.root, view.mount
		if kind == "cgroup" {
			local, err := read(path.Join(dir, "memory.limit_in_bytes"))
			if err != nil {
				return 0, "", err
			}
			if err := apply(local, "cgroup v1 memory.limit_in_bytes"); err != nil {
				return 0, "", err
			}
			stat, err := read(path.Join(dir, "memory.stat"))
			if err != nil {
				return 0, "", err
			}
			hasHierarchy := false
			for row := range strings.SplitSeq(stat, "\n") {
				key, val, _ := strings.Cut(row, " ")
				if key == "hierarchical_memory_limit" {
					hasHierarchy = true
					if err := apply(val, "cgroup v1 hierarchical_memory_limit"); err != nil {
						return 0, "", err
					}
				}
			}
			// Older memory.stat formats omit the effective hierarchy limit.
			for !hasHierarchy && dir != mountPoint {
				dir = path.Dir(dir)
				hierarchy, err := read(path.Join(dir, "memory.use_hierarchy"))
				if err != nil {
					return 0, "", err
				}
				if hierarchy == "0" {
					break
				}
				if hierarchy != "1" {
					return 0, "", errors.New("invalid memory.use_hierarchy")
				}
				limit, err := read(path.Join(dir, "memory.limit_in_bytes"))
				if err != nil {
					return 0, "", err
				}
				if err := apply(limit, "cgroup v1 memory.limit_in_bytes"); err != nil {
					return 0, "", err
				}
			}
			continue
		}
		for {
			value, err := read(path.Join(dir, "memory.max"))
			switch {
			case err == nil:
				if value != "max" {
					if err := apply(value, "cgroup v2 memory.max"); err != nil {
						return 0, "", err
					}
				}
			case !errors.Is(err, fs.ErrNotExist):
				return 0, "", err
			case dir != mountPoint:
				controls, readErr := read(path.Join(path.Dir(dir), "cgroup.subtree_control"))
				if readErr != nil {
					return 0, "", readErr
				}
				if slices.Contains(strings.Fields(controls), "memory") {
					return 0, "", err
				}
			case mountRoot != "/":
				// At a delegated mount root the controlling parent may be invisible.
				if _, e := read(path.Join(dir, "memory.current")); e == nil {
					return 0, "", err
				} else if !errors.Is(e, fs.ErrNotExist) {
					return 0, "", e
				}
			}
			if dir == mountPoint {
				break
			}
			dir = path.Dir(dir)
		}
	}
	return cap, source, nil
}

type cgroupView struct{ dir, root, mount string }

func governingCgroups(root fs.FS, mounts, kind, member string) ([]cgroupView, error) {
	if path.Clean(member) != member {
		return nil, errors.New("process cgroup outside visible namespace")
	}
	decode := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, "\\")
	var direct, relative []cgroupView
	for line := range strings.SplitSeq(mounts, "\n") {
		before, after, ok := strings.Cut(line, " - ")
		if !ok {
			continue
		}
		fields, dev := strings.Split(before, " "), strings.Split(after, " ")
		if len(fields) < 6 || len(dev) < 3 || dev[0] != kind || kind == "cgroup" && !slices.Contains(strings.Split(dev[2], ","), "memory") {
			continue
		}
		base, mount := decode.Replace(fields[3]), decode.Replace(fields[4])
		view := cgroupView{mount: mount, root: base}
		if base == "/" || member == base || strings.HasPrefix(member, base+"/") {
			view.dir = path.Join(mount, strings.TrimPrefix(member, base))
			direct = append(direct, view)
		} else {
			view.dir = path.Join(mount, member)
			relative = append(relative, view)
		}
	}
	if len(direct) > 0 {
		var visible []cgroupView
		for _, v := range direct {
			_, err := fs.Stat(root, strings.TrimPrefix(v.dir, "/"))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			visible = append(visible, v)
		}
		if len(visible) > 0 {
			return visible, nil
		}
	}
	var verified []cgroupView
	var evidenceErr error
	for _, v := range relative {
		ok, err := containsCaller(root, v.dir, kind)
		if err != nil {
			evidenceErr = errors.Join(evidenceErr, err)
		}
		if ok {
			verified = append(verified, v)
		}
	}
	if len(verified) > 0 {
		return verified, nil
	}
	return nil, errors.Join(fmt.Errorf("no verified %s mount for process membership", kind), evidenceErr)
}

func containsCaller(root fs.FS, dir, kind string) (bool, error) {
	// /proc/self/cgroup describes the thread-group leader, whose TID equals the PID.
	list := "cgroup.threads"
	if kind == "cgroup" {
		list = "tasks"
	}
	pid := strconv.Itoa(os.Getpid())
	var cause error
	for _, name := range []string{"cgroup.procs", list} {
		f, err := root.Open(strings.TrimPrefix(path.Join(dir, name), "/"))
		if err != nil {
			cause = errors.Join(cause, err)
			continue
		}
		scan := bufio.NewScanner(f)
		for scan.Scan() {
			if scan.Text() == pid {
				f.Close()
				return true, nil
			}
		}
		cause = errors.Join(cause, scan.Err(), f.Close())
	}
	return false, cause
}
