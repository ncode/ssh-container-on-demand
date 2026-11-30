//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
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
			if got := filepath.Dir(probe.Name()); got != "/tmp" {
				t.Fatalf("ext4 probe parent %q differs from worker state parent", got)
			}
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
			if err := formatRootDisk(t.Context(), probe, size, 1024); err != nil {
				t.Fatal(err)
			}
			b, i, err := rootDiskCapacity(probe)
			if err != nil || b == 0 || i == 0 {
				t.Fatalf("probe capacity: %d blocks, %d inodes, %v", b, i, err)
			}
			path := filepath.Join(t.TempDir(), "private.ext4")
			if err := createRootDisk(t.Context(), path, size, 1024); err != nil {
				t.Fatal(err)
			}
			disk, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer disk.Close()
			for _, formatted := range []*os.File{probe, disk} {
				var flags [12]byte
				if _, err := formatted.ReadAt(flags[:], 1024+0x5c); err != nil {
					t.Fatal(err)
				}
				const dirIndex = 0x20
				const dirNlink = 0x20
				if binary.LittleEndian.Uint32(flags[:4])&dirIndex == 0 || binary.LittleEndian.Uint32(flags[8:])&dirNlink == 0 {
					t.Fatal("formatted ext4 lacks directory indexing or large directory link counts")
				}
			}
			blocks, inodes, err := rootDiskCapacity(disk)
			if err != nil || blocks != b || inodes != i {
				t.Fatalf("private disk capacity: %d blocks, %d inodes, %v", blocks, inodes, err)
			}
		})
	}
	if err := (rootDiskPlan{inodes: 1024}).validate(t.Context(), 0); err == nil {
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

// Cancel at a real storage boundary while keeping the test independent of machine speed.
type cancelOnProgress struct {
	context.Context
	check func()
}

func (c cancelOnProgress) Err() error {
	c.check()
	return c.Context.Err()
}

func TestCancelActiveStorage(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	probe, err := openDiskProbe()
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	writing := cancelOnProgress{ctx, func() {
		info, err := probe.Stat()
		if err != nil {
			t.Fatal(err)
		}
		if info.Sys().(*syscall.Stat_t).Blocks > 0 {
			cancel()
		}
	}}
	if err := formatRootDisk(writing, probe, 512*mib, 32768); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation after block allocation: %v", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
	var archive bytes.Buffer
	w := tar.NewWriter(&archive)
	for _, name := range []string{"one", "two", "three"} {
		if err := w.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeDir}); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	reading, stop := context.WithCancel(t.Context())
	defer stop()
	r := &cancelArchiveRead{bytes.NewReader(archive.Bytes()), stop}
	if _, err := readFinalArchive(reading, r); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation during archive scan", err)
	}
}

func TestCancelPrivateDiskFormatting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private.ext4")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	writing := cancelOnProgress{ctx, func() {
		info, err := os.Stat(path)
		if errors.Is(err, os.ErrNotExist) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if info.Sys().(*syscall.Stat_t).Blocks > 0 {
			cancel()
		}
	}}
	if err := createRootDisk(writing, path, 512*mib, 32768); !errors.Is(err, context.Canceled) {
		t.Fatalf("private disk formatting after cancellation: %v", err)
	}
}

type cancelArchiveRead struct {
	*bytes.Reader
	cancel context.CancelFunc
}

func (r *cancelArchiveRead) ReadAt(b []byte, off int64) (int, error) {
	n, err := r.Reader.ReadAt(b, off)
	if n > 0 {
		r.cancel()
	}
	return n, err
}
