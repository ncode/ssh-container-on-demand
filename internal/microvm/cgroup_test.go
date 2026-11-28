package microvm

import (
	"errors"
	"io/fs"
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
			f := fstest.MapFS{"proc/self/cgroup": {Data: []byte(tc.membership)}, "proc/self/mountinfo": {Data: []byte(tc.mounts)}}
			for k, v := range tc.files {
				f[k] = &fstest.MapFile{Data: []byte(v)}
			}
			got, _, err := cgroupMemory(f, 8<<20)
			if (err != nil) != tc.bad || err == nil && got != tc.want {
				t.Fatalf("capacity %d, error %v", got, err)
			}
		})
	}
	f := fstest.MapFS{"proc/self/cgroup": {Data: []byte("0::/")}, "proc/self/mountinfo": {Data: []byte(v2)}, "mount path/memory.max": {}}
	if _, _, err := cgroupMemory(denyLimit{f}, 8<<20); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("active limit: %v", err)
	}
}

type denyLimit struct{ fs.FS }

func (f denyLimit) Open(name string) (fs.File, error) {
	if name == "mount path/memory.max" {
		return nil, fs.ErrPermission
	}
	return f.FS.Open(name)
}

func TestKernelWithoutCgroupSupport(t *testing.T) {
	f := fstest.MapFS{"proc/filesystems": {Data: []byte("nodev\tproc\n\text4\n")}}
	got, source, err := cgroupMemory(f, 8<<20)
	if err != nil || got != 8<<20 || source != "physical RAM" {
		t.Fatalf("kernel without cgroups: %d %s %v", got, source, err)
	}
	f["proc/filesystems"] = &fstest.MapFile{Data: []byte("nodev\tproc\nnodev\tcgroup2\n")}
	if _, _, err := cgroupMemory(f, 8<<20); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing membership on cgroup kernel: %v", err)
	}
}
