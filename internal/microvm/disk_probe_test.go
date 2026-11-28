//go:build linux || (darwin && cgo)

package microvm

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestExt4ProbeLifetime(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	for _, size := range []int64{160 * mib, 512 * mib} {
		t.Run(fmt.Sprintf("%dMiB", size/mib), func(t *testing.T) {
			probe, err := openDiskProbe()
			if err != nil {
				t.Fatal(err)
			}
			defer probe.Close()
			st, err := probe.Stat()
			if err != nil {
				t.Fatal(err)
			}
			if st.Size() != 0 || st.Sys().(*syscall.Stat_t).Nlink != 0 {
				t.Fatal("probe must be empty and unlinked before formatting")
			}
			if _, _, err := rootDiskCapacity(probe); err == nil {
				t.Fatal("empty probe has a readable superblock")
			}
			if err := formatRootDisk(probe, size, 1024); err != nil {
				t.Fatal(err)
			}
			b, i, err := rootDiskCapacity(probe)
			if err != nil || b == 0 || i == 0 {
				t.Fatalf("probe capacity: %d blocks, %d inodes, %v", b, i, err)
			}
			path := filepath.Join(t.TempDir(), "private.ext4")
			if err := createRootDisk(path, size, 1024); err != nil {
				t.Fatal(err)
			}
			disk, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer disk.Close()
			blocks, inodes, err := rootDiskCapacity(disk)
			if err != nil || blocks != b || inodes != i {
				t.Fatalf("private disk capacity: %d blocks, %d inodes, %v", blocks, inodes, err)
			}
		})
	}
	if err := (rootDiskPlan{inodes: 1024}).validate(0); err == nil {
		t.Fatal("zero-size probe formatted successfully")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("left %d named probe entries", len(entries))
	}
}
