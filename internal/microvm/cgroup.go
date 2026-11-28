package microvm

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
)

// cgroupMemory considers hard limits visible in the process's mount namespace.
func cgroupMemory(root fs.FS, physical uint64) (uint64, string, error) {
	read := func(file string) (string, error) {
		data, err := fs.ReadFile(root, strings.TrimPrefix(file, "/"))
		return strings.TrimSpace(string(data)), err
	}
	groups, err := read("proc/self/cgroup")
	if errors.Is(err, fs.ErrNotExist) {
		// Kernels built without cgroups omit both the membership file and the filesystem types.
		formats, readErr := read("proc/filesystems")
		if readErr != nil {
			return 0, "", readErr
		}
		types := strings.Fields(formats)
		if slices.Contains(types, "proc") && !slices.Contains(types, "cgroup") && !slices.Contains(types, "cgroup2") {
			return physical, "physical RAM", nil
		}
	}
	if err != nil {
		return 0, "", err
	}
	member, kind := "", ""
	for line := range strings.SplitSeq(groups, "\n") {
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
	mounts, err := read("proc/self/mountinfo")
	if err != nil {
		return 0, "", err
	}
	decode := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, "\\")
	var found bool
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
	for line := range strings.SplitSeq(mounts, "\n") {
		before, after, ok := strings.Cut(line, " - ")
		if !ok {
			continue
		}
		fields, dev := strings.Fields(before), strings.Fields(after)
		if len(fields) < 6 || len(dev) < 3 || dev[0] != kind || kind == "cgroup" && !slices.Contains(strings.Split(dev[2], ","), "memory") {
			continue
		}
		mountRoot, mountPoint := decode.Replace(fields[3]), decode.Replace(fields[4])
		rel := member
		if member == mountRoot {
			rel = ""
		} else if strings.HasPrefix(member, mountRoot+"/") {
			rel = strings.TrimPrefix(member, mountRoot+"/")
		}
		dir := path.Join(mountPoint, path.Clean("/"+rel))
		if _, err := fs.Stat(root, strings.TrimPrefix(dir, "/")); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return 0, "", err
		}
		found = true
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
	if !found {
		return 0, "", fmt.Errorf("no visible %s mount for process membership", kind)
	}
	return cap, source, nil
}
