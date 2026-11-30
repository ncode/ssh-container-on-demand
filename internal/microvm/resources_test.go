//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlanExt4WithManyFiles(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "image.tar")
	out, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}
	writer := tar.NewWriter(out)
	const files = 21000
	for i := range files {
		if err := writer.WriteHeader(&tar.Header{
			Name: fmt.Sprintf("files/%06d", i), Mode: 0644, Size: 1,
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write([]byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	plan, err := planRootDisk(t.Context(), openTestArchive(t, filename), 160)
	if err != nil {
		t.Fatal(err)
	}
	disk := filepath.Join(t.TempDir(), "disk.ext4")
	if err := createRootDisk(t.Context(), disk, 160*mib, plan.inodes); err != nil {
		t.Fatal(err)
	}
	image, err := os.Open(disk)
	if err != nil {
		t.Fatal(err)
	}
	defer image.Close()
	blocks, inodes, err := rootDiskCapacity(image)
	if err != nil || inodes <= files || blocks < plan.blocks {
		t.Fatalf("formatted disk has %d free blocks and %d free inodes: %v", blocks, inodes, err)
	}
	if err := (rootDiskPlan{inodes: plan.inodes, blocks: math.MaxUint32}).validate(t.Context(), 160); err == nil ||
		!strings.Contains(err.Error(), "microvm.disk_size_mib") {
		t.Fatalf("expected capacity error for insufficient disk, got %v", err)
	}
}

func TestResolveResources(t *testing.T) {
	for _, test := range []struct {
		name      string
		resources Resources
		rootfs    uint64
		memory    uint64
		wantError bool
	}{
		{"small RAM root", Resources{CPUs: 1}, 1 << 20, 512, false},
		{"large RAM root", Resources{CPUs: 1}, 255 << 20, 766, false},
		{"disk root", Resources{CPUs: 1, DiskSizeMiB: 512}, 255 << 20, 512, false},
		{"explicit memory", Resources{CPUs: 1, MemoryMiB: 768}, 1 << 20, 768, false},
		{"zero CPUs", Resources{}, 1 << 20, 0, true},
		{"insufficient memory", Resources{CPUs: 1, MemoryMiB: 512}, 255 << 20, 0, true},
		{"insufficient disk", Resources{CPUs: 1, DiskSizeMiB: 128}, 255 << 20, 0, true},
		{"disk above limit", Resources{CPUs: 1, DiskSizeMiB: 65537}, 1 << 20, 0, true},
		{"oversize memory", Resources{CPUs: 1, MemoryMiB: math.MaxUint64}, 1 << 20, 0, true},
		{"oversize CPUs", Resources{CPUs: math.MaxUint64}, 1 << 20, 0, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.resources.resolve(test.rootfs, 1)
			if test.wantError {
				if err == nil {
					t.Fatalf("accepted %+v", test.resources)
				}
				return
			}
			if err != nil || got.MemoryMiB != test.memory {
				t.Fatalf("resolved = %+v, error = %v; want memory %d", got, err, test.memory)
			}
		})
	}
}

func TestGuestMemoryAdmission(t *testing.T) {
	for _, test := range []struct {
		memory, ceiling uint64
		connections     int
		want            string
	}{
		{768, 1024, 1, ""},
		{512, 1024, 2, ""},
		{768, 1024, 2, "--max-connections 2"},
		{768, 512, 2, "microvm.memory_mib requires 768 MiB"},
		{512, math.MaxUint64, math.MaxInt, "--max-connections"},
	} {
		err := validateGuestMemory(test.memory, test.ceiling, test.connections, "cgroup v2 memory.max")
		if test.want == "" && err == nil {
			continue
		}
		if test.want == "" || err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%d guest(s) of %d MiB under %d MiB: got %v, want %q", test.connections, test.memory, test.ceiling, err, test.want)
		}
	}
}

func TestRAMPlanAccountsForPagesAndAliases(t *testing.T) {
	file := filepath.Join(t.TempDir(), "root.tar")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	w := tar.NewWriter(f)
	for _, h := range []tar.Header{{Name: "nested/data", Size: 1}, {Name: "alias", Linkname: "nested/data", Typeflag: tar.TypeLink}, {Name: "nested/empty"}} {
		if err := w.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if h.Size != 0 {
			_, err = w.Write([]byte{1})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	for _, page := range []uint64{4096, 16384, 65536} {
		plan, err := planRAMRoot(t.Context(), openTestArchive(t, file), page)
		if err != nil {
			t.Fatal(err)
		}
		if plan.data != page || plan.names != 5 || plan.aliases != 1 {
			t.Fatalf("page %d: plan %+v", page, plan)
		}
	}
}

func TestRAMAdmission(t *testing.T) {
	plan := ramRootPlan{names: 65536, data: 256 * mib}
	auto, err := plan.resolve(Resources{CPUs: 1}, 65*mib, 1)
	if err != nil || auto.MemoryMiB <= 512 || auto.RootInodes < 65536+1024 {
		t.Fatalf("automatic: %+v, %v", auto, err)
	}
	more, err := plan.resolve(Resources{CPUs: 1, MemoryMiB: auto.MemoryMiB + 100}, 65*mib, 1)
	if err != nil || more.MemoryMiB != auto.MemoryMiB+100 || more.RootInodes <= auto.RootInodes {
		t.Fatalf("explicit: %+v, %v", more, err)
	}
	for _, p := range []ramRootPlan{{data: math.MaxUint64}, {names: math.MaxUint64}, {metadata: math.MaxUint64}} {
		if _, err := p.resolve(Resources{CPUs: 1}, 1, 1); err == nil {
			t.Fatal("accepted overflow")
		}
	}
	if _, err := plan.resolve(Resources{CPUs: 1}, math.MaxUint64, 1); err == nil {
		t.Fatal("accepted excessive archive size")
	}
}

func TestRAMMountRoundsUpEnoughDataPages(t *testing.T) {
	p := ramRootPlan{data: 320*mib + 4096}
	r, err := p.resolve(Resources{CPUs: 1}, mib, 1)
	if err != nil || r.MemoryMiB/2*mib < p.data+32*mib {
		t.Fatalf("tmpfs smaller than data reserve: %+v, %v", r, err)
	}
}

func openTestArchive(t *testing.T, name string) *os.File {
	t.Helper()
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}
