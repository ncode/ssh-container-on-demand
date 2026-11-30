//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/tarball"
)

func exportTestRootFS(img v1.Image, path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if err := errors.Join(exportRootFS(context.Background(), img, f), f.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}

type observedLayer struct {
	v1.Layer
	onRead func()
}

func (l observedLayer) Uncompressed() (io.ReadCloser, error) {
	l.onRead()
	return l.Layer.Uncompressed()
}

func TestDeletedPayloadUsesNoTemporaryDisk(t *testing.T) {
	dir := t.TempDir()
	layer := func(name, data string) v1.Layer {
		t.Helper()
		var raw bytes.Buffer
		writer := tar.NewWriter(&raw)
		if err := writer.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(data))}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(writer, data); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		out, err := tarball.LayerFromReader(&raw)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	reads := 0
	bottom := observedLayer{layer("discarded", strings.Repeat("data", 2048)), func() {
		reads++
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 1 {
			t.Fatalf("unexpected export state during indexing: %v %v", entries, err)
		}
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil || !stageNamePattern.MatchString(entry.Name()) || info.Size() != 0 {
				t.Fatal("indexing stored discarded payload bytes", err)
			}
		}
	}}
	image, err := mutate.AppendLayers(empty.Image, bottom, layer(".wh.discarded", ""))
	if err != nil {
		t.Fatal(err)
	}
	digest, err := image.Digest()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prepareCachedRootFS(t.Context(), dir, image, digest); err != nil {
		t.Fatal(err)
	}
	if reads != 1 {
		t.Fatalf("discarded layer was read %d times, want 1", reads)
	}
}

func TestVersionedRootFSCache(t *testing.T) {
	cache := t.TempDir()
	digest, err := empty.Image.Digest()
	if err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(cache, "rootfs-v2-"+digest.Algorithm+"-"+digest.Hex+".tar")
	old := bytes.Repeat([]byte{'x'}, 512)
	if err := os.WriteFile(legacy, old, 0400); err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	for range 4 {
		workers.Go(func() {
			path, err := prepareCachedRootFS(t.Context(), cache, empty.Image, digest)
			if err != nil || path == legacy {
				t.Errorf("prepared cache = %q, %v", path, err)
				return
			}
			data, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(data, make([]byte, 1024)) {
				t.Errorf("expected complete empty tar, read %d bytes: %v", len(data), err)
			}
		})
	}
	workers.Wait()
	if data, err := os.ReadFile(legacy); err != nil || !bytes.Equal(old, data) {
		t.Fatalf("legacy entry modified: %v", err)
	}
	entries, err := os.ReadDir(cache)
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected legacy entry and one current entry, got %v: %v", entries, err)
	}
}

func TestFailedExportDoesNotPublishCacheEntry(t *testing.T) {
	var data bytes.Buffer
	writer := tar.NewWriter(&data)
	if err := writer.WriteHeader(&tar.Header{Name: "unresolved", Typeflag: tar.TypeLink, Linkname: "missing"}); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	layer, err := tarball.LayerFromReader(&data)
	if err != nil {
		t.Fatal(err)
	}
	img, err := mutate.AppendLayers(empty.Image, layer)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := img.Digest()
	if err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	if _, err := prepareCachedRootFS(t.Context(), cache, img, digest); err == nil {
		t.Fatal("unresolved link was accepted")
	}
	if entries, err := os.ReadDir(cache); err != nil || len(entries) != 0 {
		t.Fatalf("left entries in cache after failure: %v, %v", entries, err)
	}
}

func testLayer(t *testing.T, entries ...tar.Header) v1.Layer {
	t.Helper()
	var data bytes.Buffer
	writer := tar.NewWriter(&data)
	for i := range entries {
		header := &entries[i]
		if err := writer.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(writer, strings.Repeat(fmt.Sprintf("%c", 'a'+header.Uid%26), int(header.Size))); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	result, err := tarball.LayerFromReader(&data)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestExportRootFSPreservesHardLinksAcrossWhiteouts(t *testing.T) {
	img, err := mutate.AppendLayers(empty.Image,
		testLayer(t,
			tar.Header{Name: "saved-a", Typeflag: tar.TypeLink, Linkname: "original"},
			tar.Header{Name: "saved-b", Typeflag: tar.TypeLink, Linkname: "saved-a"},
			tar.Header{Name: "original", Mode: 0640, Uid: 1, Gid: 42, Size: 2},
			tar.Header{Name: "replaced", Mode: 0640, Uid: 2, Size: 1},
			tar.Header{Name: "saved-copy", Typeflag: tar.TypeLink, Linkname: "replaced"},
			tar.Header{Name: "opaque/old", Mode: 0640},
		),
		testLayer(t,
			tar.Header{Name: ".wh.original", Mode: 0644},
			tar.Header{Name: "replaced", Mode: 0644, Uid: 3, Size: 1},
			tar.Header{Name: ".wh.replaced", Mode: 0644},
			tar.Header{Name: "opaque/new", Mode: 0644},
			tar.Header{Name: "opaque/.wh..wh..opq", Mode: 0644},
		))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "rootfs.tar")
	if err := exportTestRootFS(img, path); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	headers := make(map[string]tar.Header)
	content := make(map[string]string)
	reader := tar.NewReader(file)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		headers[header.Name], content[header.Name] = *header, string(data)
	}
	for _, absent := range []string{"original", "opaque/old"} {
		if _, ok := headers[absent]; ok {
			t.Errorf("exported deleted path %q", absent)
		}
	}
	if _, ok := headers["opaque/new"]; !ok {
		t.Error("lost same-layer addition in opaque directory")
	}
	first, second := headers["saved-a"], headers["saved-b"]
	if first.Typeflag == tar.TypeLink {
		first, second = second, first
	}
	if content[first.Name] != "bb" || first.Uid != 1 || first.Gid != 42 ||
		second.Typeflag != tar.TypeLink || second.Linkname != first.Name {
		t.Errorf("surviving alias pair = [%+v, %+v]", first, second)
	}
	if content["replaced"] != "d" || content["saved-copy"] != "c" {
		t.Errorf("replacement = %q, lower alias = %q", content["replaced"], content["saved-copy"])
	}
}

func TestExportRootFSFlattensLayers(t *testing.T) {
	layer := func(files map[string]string, link bool) v1.Layer {
		t.Helper()
		var data bytes.Buffer
		writer := tar.NewWriter(&data)
		for name, content := range files {
			if err := writer.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(content))}); err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(writer, content); err != nil {
				t.Fatal(err)
			}
		}
		if link {
			if err := writer.WriteHeader(&tar.Header{Name: "bin/sh", Typeflag: tar.TypeSymlink, Linkname: "/bin/busybox", Mode: 0777}); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		result, err := tarball.LayerFromReader(&data)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	image, err := mutate.AppendLayers(empty.Image,
		layer(map[string]string{"old": "old", "changed": "before"}, false),
		layer(map[string]string{".wh.old": "", "changed": "after"}, true))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "rootfs.tar")
	if err := exportTestRootFS(image, path); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.Size()%512 != 0 || info.Mode().Perm() != 0600 {
		t.Fatalf("rootfs stat = %v, error = %v", info, err)
	}
	files := make(map[string]string)
	sawShell := false
	reader := tar.NewReader(file)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if header.Name == "bin" && header.Typeflag == tar.TypeDir {
			continue
		}
		if header.Name == "bin/sh" && header.Typeflag == tar.TypeSymlink && header.Linkname == "/bin/busybox" {
			sawShell = true
			continue
		}
		content, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		files[header.Name] = string(content)
	}
	if len(files) != 1 || files["changed"] != "after" {
		t.Fatalf("flattened files = %v", files)
	}
	if !sawShell {
		t.Fatal("absolute /bin/sh symlink was lost")
	}
}

func TestLayerReplacementAndDirectories(t *testing.T) {
	base := testLayer(t, tar.Header{Name: "work/only"}, tar.Header{Name: "opaque/old"}, tar.Header{Name: "tool", Size: 1}, tar.Header{Name: "alias", Typeflag: tar.TypeLink, Linkname: "tool"}, tar.Header{Name: "removed/file"})
	for _, link := range []string{"alias", "../outside"} {
		upper := testLayer(t, tar.Header{Name: "work/.wh.only"}, tar.Header{Name: "opaque/.wh..wh..opq"}, tar.Header{Name: "opaque/new"}, tar.Header{Name: "tool", Typeflag: tar.TypeSymlink, Linkname: link}, tar.Header{Name: "removed", Size: 1}, tar.Header{Name: "explicit/child"}, tar.Header{Name: "explicit", Typeflag: tar.TypeDir, Mode: 0700, Uid: 7})
		img, err := mutate.AppendLayers(empty.Image, base, upper)
		if err != nil {
			t.Fatal(err)
		}
		dest := filepath.Join(t.TempDir(), "flat")
		err = exportTestRootFS(img, dest)
		if link != "alias" {
			if err == nil || !strings.Contains(err.Error(), "layer 2") || !strings.Contains(err.Error(), "tool") {
				t.Errorf("rejected replacement: %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(dest)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		entries := map[string]tar.Header{}
		r := tar.NewReader(f)
		for {
			h, err := r.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			entries[h.Name] = *h
		}
		if entries["work"].Typeflag != tar.TypeDir || entries["work"].Mode != 0755 || entries["tool"].Linkname != "alias" || entries["alias"].Size != 1 || entries["opaque/new"].Typeflag != tar.TypeReg || entries["explicit"].Uid != 7 || entries["explicit"].Mode != 0700 {
			t.Error("incorrect final root directory or link metadata")
		}
		for _, gone := range []string{"work/only", "opaque/old", "removed/file"} {
			if _, ok := entries[gone]; ok {
				t.Errorf("surviving removed entry %s", gone)
			}
		}
	}
}

func TestImageIndexBudget(t *testing.T) {
	for _, tc := range []struct {
		name    string
		entries int
		bytes   int64
		layers  []v1.Layer
		fail    bool
	}{
		{"at entry limit", 3, 1 << 20, []v1.Layer{testLayer(t, tar.Header{Name: "a/b/c"})}, false},
		{"implicit exceeds entries", 2, 1 << 20, []v1.Layer{testLayer(t, tar.Header{Name: "a/b/c"})}, true},
		{"upper overlaps aliases", 2, 1 << 20, []v1.Layer{testLayer(t, tar.Header{Name: "a"}, tar.Header{Name: "b", Typeflag: tar.TypeLink, Linkname: "a"}), testLayer(t, tar.Header{Name: ".wh.a"})}, true},
		{"released between layers", 2, 1 << 20, []v1.Layer{testLayer(t, tar.Header{Name: "a"}), testLayer(t, tar.Header{Name: ".wh.a"}), testLayer(t, tar.Header{Name: "b"}, tar.Header{Name: "c"})}, false},
		{"large metadata", 8, 2048, []v1.Layer{testLayer(t, tar.Header{Name: "a", PAXRecords: map[string]string{"EXAMPLE.note": strings.Repeat("x", 2048)}})}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := make(map[string]*imageEntry)
			var err error
			for i, l := range tc.layers {
				err = mergeImageLayer(t.Context(), l, i, files, indexBudget{tc.entries, tc.bytes})
				if err != nil {
					break
				}
			}
			if tc.fail && (err == nil || !strings.Contains(err.Error(), "metadata")) || !tc.fail && err != nil {
				t.Fatalf("budget result: %v", err)
			}
		})
	}
}

func TestCancelledExportIsNotPublished(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	layer := observedLayer{testLayer(t, tar.Header{Name: "file", Size: 1}), cancel}
	img, err := mutate.AppendLayers(empty.Image, layer)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := img.Digest()
	if err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	_, err = prepareCachedRootFS(ctx, cache, img, digest)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled export: %v", err)
	}
	files, err := os.ReadDir(cache)
	if err != nil || len(files) != 0 {
		t.Fatalf("cancelled export cache: %v %v", files, err)
	}
}

func TestRejectEntryBeneathNonDirectory(t *testing.T) {
	img, err := mutate.AppendLayers(empty.Image, testLayer(t, tar.Header{Name: "parent", Typeflag: tar.TypeSymlink, Linkname: "elsewhere"}), testLayer(t, tar.Header{Name: "parent/child"}))
	if err != nil {
		t.Fatal(err)
	}
	if err := exportTestRootFS(img, filepath.Join(t.TempDir(), "flat")); err == nil || !strings.Contains(err.Error(), "parent") {
		t.Fatalf("inconsistent final tree: %v", err)
	}
}

func TestFinalArchiveOwnership(t *testing.T) {
	for _, tc := range []struct {
		name     string
		uid, gid int64
		valid    bool
	}{
		{"negative-user", -1, 0, false}, {"negative-group", 0, -1, false},
		{"reserved-user", 4294967295, 0, false}, {"reserved-group", 0, 4294967295, false},
		{"boundaries", 0, 4294967294, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uid, gid := int(tc.uid), int(tc.gid)
			if int64(uid) != tc.uid || int64(gid) != tc.gid {
				t.Skip("tar header ID exceeds native int")
			}
			layer := testLayer(t, tar.Header{Name: "record", Uid: uid, Gid: gid})
			img, err := mutate.AppendLayers(empty.Image, layer)
			if err != nil {
				t.Fatal(err)
			}
			check := func(err error) {
				t.Helper()
				if tc.valid && err != nil || !tc.valid && (err == nil || !strings.Contains(err.Error(), "record") || !strings.Contains(err.Error(), "ownership")) {
					t.Errorf("unexpected ownership result: %v", err)
				}
			}
			check(exportRootFS(t.Context(), img, io.Discard))
			raw, err := layer.Uncompressed()
			if err != nil {
				t.Fatal(err)
			}
			defer raw.Close()
			data, err := io.ReadAll(raw)
			if err != nil {
				t.Fatal(err)
			}
			_, err = readFinalArchive(t.Context(), bytes.NewReader(data))
			check(err)
			if !tc.valid {
				img, err = mutate.AppendLayers(img, testLayer(t, tar.Header{Name: ".wh.record"}))
				if err != nil {
					t.Fatal(err)
				}
				if err := exportRootFS(t.Context(), img, io.Discard); err != nil {
					t.Fatalf("removed entry: %v", err)
				}
			}
		})
	}
}

func TestCachedTarTermination(t *testing.T) {
	var archive bytes.Buffer
	writer := tar.NewWriter(&archive)
	payload := make([]byte, 1025)
	if err := writer.WriteHeader(&tar.Header{Name: "zeros", Mode: 0644, Size: int64(len(payload))}); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	full := archive.Bytes()
	for _, tc := range []struct {
		name  string
		data  []byte
		valid bool
	}{
		{"complete", full, true},
		{"empty", make([]byte, 1024), true},
		{"one empty block", make([]byte, 512), false},
		{"zero payload and padding", full[:len(full)-1024], false},
		{"one terminator", full[:len(full)-512], false},
		{"short payload", full[:1024], false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "rootfs.tar")
			if err := os.WriteFile(p, tc.data, 0400); err != nil {
				t.Fatal(err)
			}
			f := openTestArchive(t, p)
			_, ramErr := planRAMRoot(t.Context(), f, 4096)
			_, diskErr := planRootDisk(t.Context(), f, 512)
			if (ramErr == nil) != tc.valid || (diskErr == nil) != tc.valid {
				t.Errorf("valid = %v, RAM = %v, ext4 = %v", tc.valid, ramErr, diskErr)
			}
		})
	}
}

func TestFinalEntryTypeBeforePublication(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kind  byte
		upper string
	}{
		{"surviving FIFO", tar.TypeFifo, ""},
		{"surviving device", tar.TypeChar, ""},
		{"removed FIFO", tar.TypeFifo, ".wh.node"},
		{"replaced device", tar.TypeBlock, "node"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			layers := []v1.Layer{testLayer(t, tar.Header{Name: "node", Typeflag: tc.kind})}
			if tc.upper != "" {
				layers = append(layers, testLayer(t, tar.Header{Name: tc.upper, Typeflag: tar.TypeReg}))
			}
			img, err := mutate.AppendLayers(empty.Image, layers...)
			if err != nil {
				t.Fatal(err)
			}
			digest, err := img.Digest()
			if err != nil {
				t.Fatal(err)
			}
			cache := t.TempDir()
			_, err = prepareCachedRootFS(t.Context(), cache, img, digest)
			if tc.upper != "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "node") || !strings.Contains(err.Error(), "type") {
				t.Fatalf("unexpected export result: %v", err)
			}
			if files, err := os.ReadDir(cache); err != nil || len(files) != 0 {
				t.Fatalf("cache after rejected export: %v, %v", files, err)
			}
		})
	}
}

func TestExistingCacheUnsupportedEntry(t *testing.T) {
	archive, err := os.CreateTemp(t.TempDir(), "archive")
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	w := tar.NewWriter(archive)
	if err := w.WriteHeader(&tar.Header{Name: "node", Typeflag: tar.TypeFifo}); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	_, diskErr := planRootDisk(t.Context(), archive, 512)
	_, ramErr := planRAMRoot(t.Context(), archive, 4096)
	for _, err := range []error{diskErr, ramErr} {
		if err == nil || !strings.Contains(err.Error(), "node") {
			t.Fatalf("expected unsupported node diagnostic, got %v", err)
		}
	}
}
