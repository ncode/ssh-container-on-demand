package microvm

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

type mountedFixture struct {
	fs.FS
	mounts map[string]string
}

func (f mountedFixture) openGroup(id, dir, file string) (fs.File, error) {
	for _, p := range []string{dir, path.Join(dir, file)} {
		for current := p; current != "/"; current = path.Dir(current) {
			if actual, ok := f.mounts[current]; ok {
				if id != actual {
					return nil, fmt.Errorf("mount %s covers %s", actual, p)
				}
				break
			}
		}
	}
	if file != "." {
		if _, err := fs.Stat(f.FS, strings.TrimPrefix(dir, "/")); err != nil {
			return nil, fmt.Errorf("group directory unavailable: %v", err)
		}
	}
	return f.Open(strings.TrimPrefix(path.Join(dir, file), "/"))
}

func TestGoverningMountIdentity(t *testing.T) {
	for _, controller := range []string{"v2", "v1"} {
		for _, tc := range []struct {
			name, covered, other, alias string
			want                        uint64
		}{
			{"looser-leaf", "/main/team/app", "8589934592", "", 0},
			{"looser-with-alias", "/main/team/app", "8589934592", "/", 512 << 20},
			{"stricter-with-alias", "/main/team/app", "33554432", "/", 512 << 20},
			{"individual-control", "/main/team/app/LIMIT", "33554432", "/", 512 << 20},
			{"hidden-parent", "/main/team", "8589934592", "/team/app", 0},
		} {
			for _, reverse := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/reverse=%t", controller, tc.name, reverse), func(t *testing.T) {
					limit, kind, member := "memory.max", "cgroup2 cgroup rw", "0::/team/app"
					if controller == "v1" {
						limit, kind, member = "memory.limit_in_bytes", "cgroup cgroup rw,memory", "1:memory:/team/app"
					}
					covered := strings.Replace(tc.covered, "LIMIT", limit, 1)
					main := "11 1 0:8 / /main rw - " + kind + "\n"
					cover := "13 11 0:8 /sibling " + covered + " rw - " + kind + "\n"
					alias := ""
					if tc.alias != "" {
						alias = "12 1 0:8 " + tc.alias + " /alias rw - " + kind + "\n"
					}
					mounts := main + cover + alias
					if reverse {
						mounts = alias + cover + main
					}
					files := fstest.MapFS{}
					put := func(file, value string) { files[strings.TrimPrefix(file, "/")] = &fstest.MapFile{Data: []byte(value)} }
					put("proc/thread-self/cgroup", member)
					put("proc/thread-self/mountinfo", mounts)
					for _, base := range []string{"/main", "/alias"} {
						for _, sub := range []string{"", "team", "team/app"} {
							dir := path.Join(base, sub)
							value := "8589934592"
							if sub == "team/app" || base == "/alias" && tc.alias == "/team/app" {
								value = "536870912"
							}
							if dir == covered || strings.HasPrefix(dir, covered+"/") || path.Join(dir, limit) == covered {
								value = tc.other
							}
							put(path.Join(dir, limit), value)
							put(path.Join(dir, "memory.stat"), "cache 0")
							put(path.Join(dir, "memory.use_hierarchy"), "1")
						}
					}
					f := mountedFixture{files, map[string]string{"/main": "11", "/alias": "12", covered: "13"}}
					got, _, err := cgroupMemory(f, 16<<30, os.Getpid())
					if tc.want == 0 {
						if err == nil {
							t.Fatalf("unverified capacity %d", got)
						}
					} else if got != tc.want || err != nil {
						t.Fatalf("capacity %d, want %d: %v", got, tc.want, err)
					}
				})
			}
		}
	}
}

type mountSnapshots struct {
	mountedFixture
	reads    int
	unstable bool
}

func (f *mountSnapshots) ReadFile(name string) ([]byte, error) {
	data, err := fs.ReadFile(f.FS, name)
	if name == "proc/thread-self/mountinfo" && err == nil {
		f.reads++
		if f.unstable || f.reads == 1 {
			data = append([]byte(fmt.Sprintf("%d 1 0:1 / /unused rw - tmpfs tmpfs rw\n", f.reads)), data...)
		}
	}
	return data, err
}

func TestCgroupMountSnapshotRetry(t *testing.T) {
	for _, unstable := range []bool{false, true} {
		f := &mountSnapshots{mountedFixture: mountedFixture{FS: fstest.MapFS{
			"proc/thread-self/cgroup":    {Data: []byte("0::/app")},
			"proc/thread-self/mountinfo": {Data: []byte("3 2 0:4 / /full rw - cgroup2 cgroup rw\n")},
			"full/app/memory.max":        {Data: []byte("512")},
		}}, unstable: unstable}
		got, _, err := cgroupMemory(f, 8192, os.Getpid())
		if f.reads != 4 || unstable && (err == nil || got != 0) || !unstable && (err != nil || got != 512) {
			t.Fatalf("unstable=%t, reads=%d, capacity=%d, error=%v", unstable, f.reads, got, err)
		}
	}
}

func TestCoveredMembershipEvidence(t *testing.T) {
	files := fstest.MapFS{
		"proc/thread-self/cgroup":    {Data: []byte("0::/app")},
		"proc/thread-self/mountinfo": {Data: []byte("3 2 0:4 /delegated /alias rw - cgroup2 cgroup rw\n")},
		"alias/app/cgroup.procs":     {Data: []byte(strconv.Itoa(os.Getpid()))},
		"alias/app/memory.max":       {Data: []byte("512")},
		"alias/memory.max":           {Data: []byte("max")},
	}
	f := mountedFixture{files, map[string]string{"/alias": "3", "/alias/app/cgroup.procs": "4"}}
	if _, _, err := cgroupMemory(f, 8192, os.Getpid()); err == nil {
		t.Fatal("accepted membership from an unrelated mount")
	}
	files["alias/app/cgroup.threads"] = &fstest.MapFile{Data: []byte(strconv.Itoa(os.Getpid()))}
	if got, _, err := cgroupMemory(f, 8192, os.Getpid()); got != 512 || err != nil {
		t.Fatalf("verified thread membership: %d %v", got, err)
	}
}

type failingControl struct{ fs.File }

func (f failingControl) Read([]byte) (int, error) { return 0, fs.ErrPermission }

type deniedControlRead struct{ mountedFixture }

func (f deniedControlRead) openGroup(id, dir, name string) (fs.File, error) {
	file, err := f.mountedFixture.openGroup(id, dir, name)
	if err == nil && name == "memory.max" {
		return failingControl{file}, nil
	}
	return file, err
}

func TestCgroupControlReadFailure(t *testing.T) {
	f := deniedControlRead{mountedFixture{FS: fstest.MapFS{
		"proc/thread-self/cgroup":    {Data: []byte("0::/")},
		"proc/thread-self/mountinfo": {Data: []byte("3 2 0:4 / /full rw - cgroup2 cgroup rw\n")},
		"full/memory.max":            {Data: []byte("512")},
	}}}
	if _, _, err := cgroupMemory(f, 8192, os.Getpid()); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("lost controller read failure: %v", err)
	}
}
