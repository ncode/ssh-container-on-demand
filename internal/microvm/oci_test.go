//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"bytes"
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
		if err != nil || len(entries) != 0 {
			t.Errorf("deleted payloads should not be staged: %v, %v", entries, err)
		}
	}}
	image, err := mutate.AppendLayers(empty.Image, bottom, layer(".wh.discarded", ""))
	if err != nil {
		t.Fatal(err)
	}
	if err := exportRootFS(image, filepath.Join(dir, "rootfs.tar")); err != nil {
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
	legacy := filepath.Join(cache, "rootfs-"+digest.Hex+".tar")
	old := bytes.Repeat([]byte{'x'}, 512)
	if err := os.WriteFile(legacy, old, 0400); err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	for range 4 {
		workers.Go(func() {
			path, err := prepareCachedRootFS(cache, empty.Image, digest)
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
	if _, err := prepareCachedRootFS(cache, img, digest); err == nil {
		t.Fatal("unresolved link was accepted")
	}
	if entries, err := os.ReadDir(cache); err != nil || len(entries) != 0 {
		t.Fatalf("left entries in cache after failure: %v, %v", entries, err)
	}
}

func TestExportRootFSPreservesHardLinksAcrossWhiteouts(t *testing.T) {
	layer := func(entries ...tar.Header) v1.Layer {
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
	img, err := mutate.AppendLayers(empty.Image,
		layer(
			tar.Header{Name: "saved-a", Typeflag: tar.TypeLink, Linkname: "original"},
			tar.Header{Name: "saved-b", Typeflag: tar.TypeLink, Linkname: "saved-a"},
			tar.Header{Name: "original", Mode: 0640, Uid: 1, Gid: 42, Size: 2},
			tar.Header{Name: "replaced", Mode: 0640, Uid: 2, Size: 1},
			tar.Header{Name: "saved-copy", Typeflag: tar.TypeLink, Linkname: "replaced"},
			tar.Header{Name: "opaque/old", Mode: 0640},
		),
		layer(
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
	if err := exportRootFS(img, path); err != nil {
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
	if err := exportRootFS(image, path); err != nil {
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
