//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

func TestExt4LinkGeometry(t *testing.T) {
	for _, size := range []uint64{160, 511, 512} {
		disk := filepath.Join(t.TempDir(), "disk")
		if err := createRootDisk(t.Context(), disk, int64(size*mib), 1024); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(disk)
		if err != nil {
			t.Fatal(err)
		}
		var logBlock [4]byte
		_, err = f.ReadAt(logBlock[:], 1024+24)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		block := 1024 << binary.LittleEndian.Uint32(logBlock[:])
		if (size < 512 && block != 1024) || (size == 512 && block != 4096) {
			t.Fatalf("%d MiB uses %d-byte blocks", size, block)
		}
		for _, target := range []string{strings.Repeat("a", 1023), strings.Repeat("é", 512), strings.Repeat("a", 1104), strings.Repeat("b", 4095), strings.Repeat("b", 4096)} {
			entry := tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: target}
			filename := filepath.Join(t.TempDir(), "root.tar")
			out, err := os.Create(filename)
			if err != nil {
				t.Fatal(err)
			}
			w := tar.NewWriter(out)
			if err := w.WriteHeader(&entry); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			if err := out.Close(); err != nil {
				t.Fatal(err)
			}
			_, err = planRootDisk(t.Context(), openTestArchive(t, filename), size)
			need := len(target) + 1
			if need <= block {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "link") || !strings.Contains(err.Error(), fmt.Sprint(need)) || !strings.Contains(err.Error(), fmt.Sprint(block)) {
				t.Errorf("ext4 accepted or misdiagnosed %d bytes for %d-byte blocks: %v", need, block, err)
			}
		}
	}
}

func TestExt4NamesPerInode(t *testing.T) {
	for _, names := range []int{65000, 65001} {
		filename := filepath.Join(t.TempDir(), "root.tar")
		f, err := os.Create(filename)
		if err != nil {
			t.Fatal(err)
		}
		w := tar.NewWriter(f)
		header := func(h tar.Header) {
			t.Helper()
			if err := w.WriteHeader(&h); err != nil {
				t.Fatal(err)
			}
		}
		for i := 1; i < names; i++ {
			header(tar.Header{Name: fmt.Sprintf("aliases/%d", i), Typeflag: tar.TypeLink, Linkname: "data"})
		}
		header(tar.Header{Name: "independent-alias", Typeflag: tar.TypeLink, Linkname: "other"})
		for _, name := range []string{"data", "other"} {
			header(tar.Header{Name: name, Mode: 0644, Size: 1})
			if _, err := io.WriteString(w, "a"); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		_, err = planRootDisk(t.Context(), openTestArchive(t, filename), 512)
		if names == 65000 && err != nil {
			t.Fatal(err)
		}
		if names == 65001 && (err == nil || !strings.Contains(err.Error(), "data") || !strings.Contains(err.Error(), "65001") || !strings.Contains(err.Error(), "65000")) {
			t.Fatalf("expected per-inode limit: %v", err)
		}
	}
}

func testGuestExt4Links(t *testing.T, ctx context.Context, binary, kernel, image string) {
	ref, err := name.ParseReference(image)
	if err != nil {
		t.Fatal(err)
	}
	base, err := remote.Image(ref, remote.WithContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	add := func(img v1.Image, headers ...tar.Header) v1.Image {
		t.Helper()
		result, err := mutate.AppendLayers(img, testLayer(t, headers...))
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	reject := func(image string, disk uint64, parts ...string) {
		t.Helper()
		home := t.TempDir()
		for range 2 {
			_, err := launchService(t, ctx, binary, kernel, image, home, disk, 768, 1)
			if err == nil {
				t.Fatal("incompatible ext4 image opened the listener")
			}
			for _, part := range append(parts, "microvm.disk_size_mib") {
				if !strings.Contains(err.Error(), part) {
					t.Fatalf("ext4 admission missing %q: %v", part, err)
				}
			}
		}
	}
	target := strings.Repeat("a/", 552)
	long := add(base, tar.Header{Name: "long-link", Typeflag: tar.TypeSymlink, Linkname: target})
	refLong := publishGuestImage(t, ctx, long)
	reject(refLong, 160, "long-link", "1105", "1024")
	t.Run("ram-target", func(t *testing.T) {
		svc, err := launchService(t, ctx, binary, kernel, refLong, t.TempDir(), 0, 768, 1)
		if err != nil {
			t.Fatal(err)
		}
		if out, err := realGuestCommand(svc.connect(t), "readlink /long-link"); err != nil || out != target {
			t.Fatalf("RAM symlink: %d bytes, %v", len(out), err)
		}
	})

	entries := []tar.Header{{Name: "links/a", Mode: 0644, Size: 1}, {Name: "links/replaced", Typeflag: tar.TypeLink, Linkname: "links/a"}}
	for i := range 65000 {
		entries = append(entries, tar.Header{Name: fmt.Sprintf("links/d%03d/n%05d", i/500, i), Typeflag: tar.TypeLink, Linkname: "links/a"})
	}
	lower := add(long, entries...)
	edge := strings.Repeat("b/", 2047) + "b"
	accepted := add(lower, tar.Header{Name: "edge-link", Typeflag: tar.TypeSymlink, Linkname: edge}, tar.Header{Name: "links/replaced", Mode: 0644, Size: 1}, tar.Header{Name: "links/d129/.wh.n64999", Mode: 0600})
	over := add(accepted, tar.Header{Name: "links/z", Typeflag: tar.TypeLink, Linkname: "links/a"})
	reject(publishGuestImage(t, ctx, over), 512, "links/a", "65001", "65000")
	svc, err := launchService(t, ctx, binary, kernel, publishGuestImage(t, ctx, accepted), t.TempDir(), 512, 768, 1)
	if err != nil {
		t.Fatal(err)
	}
	client := svc.connect(t)
	if out, err := realGuestCommand(client, "readlink /long-link"); err != nil || out != target {
		t.Fatalf("ext4 symlink: %d bytes, %v", len(out), err)
	}
	if out, err := realGuestCommand(client, "readlink /edge-link"); err != nil || out != edge {
		t.Fatalf("ext4 boundary symlink: %d bytes, %v", len(out), err)
	}
	out, err := realGuestCommand(client, "stat -c '%i %h' /links/a /links/d129/n64998 /links/replaced")
	var a, b, replaced, first, second, single int
	if _, scanErr := fmt.Sscan(out, &a, &first, &b, &second, &replaced, &single); err != nil || scanErr != nil || a != b || a == replaced || first != 65000 || second != 65000 || single != 1 {
		t.Fatalf("guest inode identities and counts: %q, %v %v", out, err, scanErr)
	}
}

func testDirectoryFanout(t *testing.T, ctx context.Context, binary, kernel, fixture string) {
	ref, err := name.ParseReference(fixture)
	if err != nil {
		t.Fatal(err)
	}
	img, err := remote.Image(ref, remote.WithContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	const count = 64999
	entries := make([]tar.Header, count)
	for i := range entries {
		entries[i] = tar.Header{Name: fmt.Sprintf("fanout/d%05d", i), Typeflag: tar.TypeDir, Mode: 0755}
	}
	img, err = mutate.AppendLayers(img, testLayer(t, entries...))
	if err != nil {
		t.Fatal(err)
	}
	s, err := launchService(t, ctx, binary, kernel, publishGuestImage(t, ctx, img), t.TempDir(), 1024, 768, 1)
	if err != nil {
		t.Fatal(err)
	}
	out, err := realGuestCommand(s.connect(t), "test -d /fanout/d00000 && test -d /fanout/d64998 && ls -1 /fanout | wc -l")
	if err != nil || strings.TrimSpace(out) != "64999" {
		t.Fatalf("extracted directories %q: %v", out, err)
	}
}
