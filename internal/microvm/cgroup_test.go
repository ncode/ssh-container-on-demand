package microvm

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCgroupMemory(t *testing.T) {
	const v2 = "3 2 0:4 /team /mount\\040path rw - cgroup2 cgroup rw\n"
	const v1 = "4 2 0:5 / /legacy rw - cgroup cgroup rw,memory\n"
	for _, tc := range []struct {
		name, membership, mounts string
		files                    map[string]string
		want                     uint64
		bad                      bool
	}{
		{"ancestor", "0::/team/child", v2, map[string]string{"mount path/child/memory.max": "max", "mount path/memory.max": "4194303", "mount path/child/memory.high": "1"}, 4194303, false},
		{"namespace child", "0::/child", v2, map[string]string{"mount path/child/memory.max": "1048575", "mount path/memory.max": "max"}, 1048575, false},
		{"zero", "0::/", v2, map[string]string{"mount path/memory.max": "0"}, 0, false},
		{"disabled child", "0::/child", v2, map[string]string{"mount path/child/cgroup.procs": "", "mount path/cgroup.subtree_control": "cpu", "mount path/memory.max": "200"}, 200, false},
		{"absent", "0::/", v2, map[string]string{"mount path/cgroup.controllers": "cpu"}, 8 << 20, false},
		{"v1 hybrid", "0::/abc\n2:cpu,memory:/child", v2 + v1, map[string]string{"legacy/child/memory.limit_in_bytes": "9223372036854771712", "legacy/child/memory.stat": "cache 40\nhierarchical_memory_limit 100"}, 100, false},
		{"v1 local", "2:memory:/child", v1, map[string]string{"legacy/child/memory.limit_in_bytes": "2048", "legacy/child/memory.stat": "hierarchical_memory_limit 4096"}, 2048, false},
		{"v1 ancestor", "2:memory:/child", v1, map[string]string{"legacy/child/memory.limit_in_bytes": "8192", "legacy/child/memory.stat": "cache 0", "legacy/memory.use_hierarchy": "1", "legacy/memory.limit_in_bytes": "4096"}, 4096, false},
		{"v1 unlimited", "2:memory:/", v1, map[string]string{"legacy/memory.limit_in_bytes": "9223372036854771712", "legacy/memory.stat": "hierarchical_memory_limit 9223372036854771712"}, 8 << 20, false},
		{"no memory", "2:cpu:/group", v1, nil, 8 << 20, false},
		{"missing active", "0::/child", v2, map[string]string{"mount path/child/cgroup.procs": "", "mount path/cgroup.subtree_control": "memory"}, 0, true},
		{"missing mount", "2:memory:/child", v2, nil, 0, true},
		{"bad", "0::/", v2, map[string]string{"mount path/memory.max": "bad"}, 0, true},
		{"overflow", "0::/", v2, map[string]string{"mount path/memory.max": "18446744073709551616"}, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fstest.MapFS{"proc/thread-self/cgroup": {Data: []byte(tc.membership)}, "proc/thread-self/mountinfo": {Data: []byte(tc.mounts)}}
			for k, v := range tc.files {
				f[k] = &fstest.MapFile{Data: []byte(v)}
			}
			if tc.mounts == v2 && !strings.HasPrefix(tc.membership, "0::/team") {
				prefix := strings.TrimPrefix(tc.membership, "0::")
				f[path.Join("mount path", prefix, "cgroup.procs")] = &fstest.MapFile{Data: []byte(strconv.Itoa(os.Getpid()))}
			}
			got, _, err := cgroupMemory(mountedFixture{FS: f}, 8<<20, os.Getpid())
			if (err != nil) != tc.bad || err == nil && got != tc.want {
				t.Fatalf("capacity %d, error %v", got, err)
			}
		})
	}
	f := fstest.MapFS{"proc/thread-self/cgroup": {Data: []byte("0::/")}, "proc/thread-self/mountinfo": {Data: []byte(v2)}, "mount path/memory.max": {}, "mount path/cgroup.procs": {Data: []byte(strconv.Itoa(os.Getpid()))}}
	if _, _, err := cgroupMemory(mountedFixture{FS: denyLimit{f}}, 8<<20, os.Getpid()); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("active limit: %v", err)
	}
}

type denyLimit struct{ fs.FS }

func (f denyLimit) Open(name string) (fs.File, error) {
	if name == "mount path/memory.max" || name == "denied/member/cgroup.procs" {
		return nil, fs.ErrPermission
	}
	return f.FS.Open(name)
}

func TestKernelWithoutCgroupSupport(t *testing.T) {
	f := fstest.MapFS{"proc/filesystems": {Data: []byte("nodev\tproc\n\text4\n")}}
	got, source, err := cgroupMemory(mountedFixture{FS: f}, 8<<20, os.Getpid())
	if err != nil || got != 8<<20 || source != "physical RAM" {
		t.Fatalf("kernel without cgroups: %d %s %v", got, source, err)
	}
	f["proc/filesystems"] = &fstest.MapFile{Data: []byte("nodev\tproc\nnodev\tcgroup2\n")}
	if _, _, err := cgroupMemory(mountedFixture{FS: f}, 8<<20, os.Getpid()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing membership on cgroup kernel: %v", err)
	}
}

func TestExactCgroupMembership(t *testing.T) {
	const full = "3 2 0:4 / /full rw - cgroup2 cgroup rw\n"
	const bind = "4 2 0:4 /other /other\\040view rw - cgroup2 cgroup rw\n"
	const alias = "5 2 0:4 /team /alias rw - cgroup2 cgroup rw\n"
	pid := strconv.Itoa(os.Getpid())
	for _, tc := range []struct {
		name, member, mounts string
		files                map[string]string
		want                 uint64
	}{
		{"trailing-v2", "0::/app:1 \n", full, map[string]string{"full/app:1 /memory.max": "536870912", "full/app:1/memory.max": "max"}, 512 << 20},
		{"trailing-v1", "4:memory:/app:1 \n", "3 2 0:4 / /full rw - cgroup cgroup rw,memory\n", map[string]string{"full/app:1 /memory.limit_in_bytes": "536870912", "full/app:1 /memory.stat": "hierarchical_memory_limit 536870912", "full/app:1/memory.limit_in_bytes": "8589934592", "full/app:1/memory.stat": "hierarchical_memory_limit 8589934592"}, 512 << 20},
		{"full first", "0::/app", full + bind, map[string]string{"full/app/memory.max": "4294967296", "other view/app/memory.max": "33554432"}, 4 << 30},
		{"bind first", "0::/app", bind + full, map[string]string{"full/app/memory.max": "4294967296", "other view/app/memory.max": "33554432"}, 4 << 30},
		{"positive evidence", "0::/app", bind + alias, map[string]string{"other view/app/cgroup.procs": "0", "other view/app/memory.max": "1", "alias/app/cgroup.threads": pid, "alias/app/memory.max": "max", "alias/memory.max": "4294967296"}, 4 << 30},
		{"ambiguous", "0::/app", bind + alias, map[string]string{"other view/app/memory.max": "1", "alias/app/memory.max": "2"}, 0},
		{"aliases", "0::/team/app", full + alias, map[string]string{"full/team/app/memory.max": "max", "full/team/memory.max": "4294967296", "alias/app/memory.max": "max", "alias/memory.max": "4294967296"}, 4 << 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fstest.MapFS{"proc/thread-self/cgroup": {Data: []byte(tc.member)}, "proc/thread-self/mountinfo": {Data: []byte(tc.mounts)}}
			for k, v := range tc.files {
				f[k] = &fstest.MapFile{Data: []byte(v)}
			}
			got, _, err := cgroupMemory(mountedFixture{FS: f}, 8<<30, os.Getpid())
			if tc.want == 0 {
				if err == nil {
					t.Fatal("accepted ambiguous view")
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("ceiling %d want %d: %v", got, tc.want, err)
			}
		})
	}
}

func TestDeniedMembershipEvidence(t *testing.T) {
	f := fstest.MapFS{"proc/thread-self/cgroup": {Data: []byte("0::/member")}, "proc/thread-self/mountinfo": {Data: []byte("4 2 0:4 /partial /denied rw - cgroup2 cgroup rw")}, "denied/member/memory.max": {Data: []byte("1")}}
	if _, _, err := cgroupMemory(mountedFixture{FS: denyLimit{f}}, 8<<20, os.Getpid()); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("expected membership permission cause, got %v", err)
	}
}

func TestMemoryOfLaunchingThread(t *testing.T) {
	const launcher = 726
	f := fstest.MapFS{
		"proc/self/cgroup":        {Data: []byte("3:memory:/leader")},
		"proc/thread-self/cgroup": {Data: []byte("3:memory:/launch")},
	}
	for _, view := range []string{"proc/self/mountinfo", "proc/thread-self/mountinfo"} {
		f[view] = &fstest.MapFile{Data: []byte("4 2 0:3 /delegated /alias rw - cgroup memory rw,memory")}
	}
	for _, leaf := range []string{"leader", "launch"} {
		base := "alias/" + leaf + "/"
		f[base+"cgroup.procs"] = &fstest.MapFile{Data: []byte(strconv.Itoa(os.Getpid()))}
		limit, task := "4096", os.Getpid()
		if leaf == "launch" {
			limit, task = "1024", launcher
		}
		f[base+"tasks"] = &fstest.MapFile{Data: []byte(strconv.Itoa(task))}
		f[base+"memory.limit_in_bytes"] = &fstest.MapFile{Data: []byte(limit)}
		f[base+"memory.stat"] = &fstest.MapFile{Data: []byte("hierarchical_memory_limit " + limit)}
	}
	got, _, err := cgroupMemory(mountedFixture{FS: f}, 8192, launcher)
	if err != nil || got != 1024 {
		t.Fatalf("launch ceiling %d, %v", got, err)
	}
	f["alias/launch/tasks"] = &fstest.MapFile{Data: []byte(strconv.Itoa(os.Getpid()))}
	if _, _, err := cgroupMemory(mountedFixture{FS: f}, 8192, launcher); err == nil {
		t.Fatal("leader alone authenticated a v1 task alias")
	}
}
