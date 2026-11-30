package microvm

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
)

type cgroupFS interface {
	fs.FS
	// openGroup verifies the directory and the opened file belong to mountID.
	// A missing file in a verified directory returns fs.ErrNotExist.
	openGroup(mountID, dir, file string) (fs.File, error)
}

var errMountChanged = errors.New("mount table changed during memory discovery")

// cgroupMemory considers hard limits visible in the process's mount namespace.
func cgroupMemory(root cgroupFS, physical uint64, tid int) (uint64, string, error) {
	for range 2 {
		groups, err := fs.ReadFile(root, "proc/thread-self/cgroup")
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
		capacity, source, limitErr := memoryFromGroups(root, physical, groups, tid)
		current, err := fs.ReadFile(root, "proc/thread-self/cgroup")
		if err != nil {
			return 0, "", err
		}
		if bytes.Equal(groups, current) && !errors.Is(limitErr, errMountChanged) {
			return capacity, source, limitErr
		}
	}
	return 0, "", errors.New("process membership or mounts changed during memory discovery")
}

func memoryFromGroups(root cgroupFS, physical uint64, groups []byte, tid int) (amount uint64, label string, resultErr error) {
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
	mounts, err := fs.ReadFile(root, "proc/thread-self/mountinfo")
	if err != nil {
		return 0, "", err
	}
	defer func() {
		current, err := fs.ReadFile(root, "proc/thread-self/mountinfo")
		if err != nil {
			amount, label, resultErr = 0, "", err
		} else if !bytes.Equal(mounts, current) {
			amount, label, resultErr = 0, "", errMountChanged
		}
	}()
	views, err := governingCgroups(root, string(mounts), kind, member, tid)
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
	// Align aliases by distance from the process leaf. A narrow bind can
	// supply a leaf value, while a wider verified view supplies its ancestors.
	var levels [][]cgroupView
	for _, v := range views {
		for depth := 0; ; depth++ {
			if depth == len(levels) {
				levels = append(levels, nil)
			}
			levels[depth] = append(levels[depth], v)
			if v.dir == v.mount {
				break
			}
			v.dir = path.Dir(v.dir)
		}
	}
	read := func(depth int, name string) (string, error) {
		var cause error
		var missing error
		for _, v := range levels[depth] {
			f, err := root.openGroup(v.id, v.dir, name)
			if err == nil {
				var data []byte
				data, err = io.ReadAll(f)
				f.Close()
				if err == nil {
					return strings.TrimSpace(string(data)), nil
				}
				if errors.Is(err, fs.ErrNotExist) {
					// A deleted open file cannot prove the controller was disabled.
					err = fmt.Errorf("cgroup control %s disappeared during read", name)
				}
			}
			if errors.Is(err, fs.ErrNotExist) {
				missing = err
			} else {
				cause = errors.Join(cause, err)
			}
		}
		if missing != nil {
			return "", missing
		}
		return "", cause
	}
	if kind == "cgroup" {
		local, err := read(0, "memory.limit_in_bytes")
		if err != nil {
			return 0, "", err
		}
		if err := apply(local, "cgroup v1 memory.limit_in_bytes"); err != nil {
			return 0, "", err
		}
		stat, err := read(0, "memory.stat")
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
		for depth := 1; !hasHierarchy && depth < len(levels); depth++ {
			hierarchy, err := read(depth, "memory.use_hierarchy")
			if err != nil {
				return 0, "", err
			}
			if hierarchy == "0" {
				break
			}
			if hierarchy != "1" {
				return 0, "", errors.New("invalid memory.use_hierarchy")
			}
			limit, err := read(depth, "memory.limit_in_bytes")
			if err != nil {
				return 0, "", err
			}
			if err := apply(limit, "cgroup v1 memory.limit_in_bytes"); err != nil {
				return 0, "", err
			}
		}
		return cap, source, nil
	}
	for depth, level := range levels {
		value, err := read(depth, "memory.max")
		switch {
		case err == nil:
			if value != "max" {
				if err := apply(value, "cgroup v2 memory.max"); err != nil {
					return 0, "", err
				}
			}
		case !errors.Is(err, fs.ErrNotExist):
			return 0, "", err
		case depth+1 < len(levels):
			controls, readErr := read(depth+1, "cgroup.subtree_control")
			if readErr != nil {
				return 0, "", readErr
			}
			if slices.Contains(strings.Fields(controls), "memory") {
				return 0, "", err
			}
		case !slices.ContainsFunc(level, func(v cgroupView) bool { return v.root == "/" }):
			// At a delegated mount root the controlling parent may be invisible.
			if _, e := read(depth, "memory.current"); e == nil {
				return 0, "", err
			} else if !errors.Is(e, fs.ErrNotExist) {
				return 0, "", e
			}
		}
	}
	return cap, source, nil
}

type cgroupView struct{ dir, root, mount, id string }

func governingCgroups(root cgroupFS, mounts, kind, member string, tid int) ([]cgroupView, error) {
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
		view := cgroupView{mount: mount, root: base, id: fields[0]}
		if base == "/" || member == base || strings.HasPrefix(member, base+"/") {
			view.dir = path.Join(mount, strings.TrimPrefix(member, base))
			direct = append(direct, view)
		} else {
			view.dir = path.Join(mount, member)
			relative = append(relative, view)
		}
	}
	var verified []cgroupView
	for _, v := range direct {
		// A hidden directory may still have a valid alias. Retain its
		// ancestors so a leaf-only alias cannot hide a governing limit.
		for dir := v.dir; ; dir = path.Dir(dir) {
			f, err := root.openGroup(v.id, dir, ".")
			if err == nil {
				f.Close()
				if dir == v.dir {
					verified = append(verified, v)
				}
				break
			}
			if !errors.Is(err, fs.ErrNotExist) {
				verified = append(verified, v)
				break
			}
			if dir == v.mount {
				break
			}
		}
	}
	var evidenceErr error
	for _, v := range relative {
		ok, err := containsCaller(root, v, kind, tid)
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

func containsCaller(root cgroupFS, v cgroupView, kind string, tid int) (bool, error) {
	// On v1, another thread can put the same process ID in a different leaf.
	lists := []string{"tasks"}
	if kind == "cgroup2" {
		lists = []string{"cgroup.procs", "cgroup.threads"}
	}
	var cause error
	for _, name := range lists {
		id := tid
		if name == "cgroup.procs" {
			id = os.Getpid()
		}
		want := strconv.Itoa(id)
		f, err := root.openGroup(v.id, v.dir, name)
		if err != nil {
			cause = errors.Join(cause, err)
			continue
		}
		scan := bufio.NewScanner(f)
		for scan.Scan() {
			if scan.Text() == want {
				f.Close()
				return true, nil
			}
		}
		cause = errors.Join(cause, scan.Err(), f.Close())
	}
	return false, cause
}
