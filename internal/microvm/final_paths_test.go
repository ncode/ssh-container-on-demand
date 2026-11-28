//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

func TestFinalRootPaths(t *testing.T) {
	edge := strings.Repeat("é", 127) + "a"
	over := edge + "a"
	relative := tar.Header{Name: "deep/inner/original", Typeflag: tar.TypeSymlink, Linkname: "../../bin/sh"}
	for _, tc := range []struct {
		name       string
		entries    []tar.Header
		diagnostic []string
	}{
		{"empty-symlink", []tar.Header{{Name: "empty-target", Typeflag: tar.TypeSymlink}}, []string{"empty-target", "empty"}},
		{"edge", []tar.Header{{Name: edge + "/" + edge}}, nil},
		{"file", []tar.Header{{Name: over}}, []string{over, "256", "255"}},
		{"parent", []tar.Header{{Name: over + "/child"}}, []string{over, "256", "255"}},
		{"alias", []tar.Header{{Name: over, Typeflag: tar.TypeLink, Linkname: "data"}, {Name: "data"}}, []string{over, "256", "255"}},
		{"shallow", []tar.Header{{Name: "shallow", Typeflag: tar.TypeLink, Linkname: "peer/other/link"}, {Name: "peer/other/link", Typeflag: tar.TypeLink, Linkname: relative.Name}, relative}, []string{"shallow", "../../bin/sh"}},
		{"safe", []tar.Header{{Name: "peer/other/link", Typeflag: tar.TypeLink, Linkname: relative.Name}, relative, {Name: "absolute", Typeflag: tar.TypeSymlink, Linkname: "/bin/sh"}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			layer := testLayer(t, tc.entries...)
			image, err := mutate.AppendLayers(empty.Image, layer)
			if err != nil {
				t.Fatal(err)
			}
			check := func(err error) {
				t.Helper()
				if len(tc.diagnostic) == 0 {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				for _, part := range tc.diagnostic {
					if err == nil || !strings.Contains(err.Error(), part) {
						t.Fatalf("wanted %q in error: %v", part, err)
					}
				}
			}
			check(exportRootFS(t.Context(), image, io.Discard))
			raw, err := layer.Uncompressed()
			if err != nil {
				t.Fatal(err)
			}
			defer raw.Close()
			archive := filepath.Join(t.TempDir(), "cached.tar")
			f, err := os.Create(archive)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = io.Copy(f, raw); err != nil {
				t.Fatal(err)
			}
			if err = f.Close(); err != nil {
				t.Fatal(err)
			}
			_, err = planRAMRoot(t.Context(), openTestArchive(t, archive), 4096)
			check(err)
			_, err = planRootDisk(t.Context(), openTestArchive(t, archive), 512)
			check(err)
		})
	}
	for _, last := range []tar.Header{{Name: ".wh.shallow"}, {Name: "shallow", Typeflag: tar.TypeReg}} {
		image, err := mutate.AppendLayers(empty.Image, testLayer(t, relative, tar.Header{Name: "shallow", Typeflag: tar.TypeLink, Linkname: relative.Name}), testLayer(t, last))
		if err != nil {
			t.Fatal(err)
		}
		if err := exportRootFS(t.Context(), image, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
}

func testGuestFinalPaths(t *testing.T, ctx context.Context, exe, kernel, image string) {
	ref, err := name.ParseReference(image)
	if err != nil {
		t.Fatal(err)
	}
	base, err := remote.Image(ref, remote.WithContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	component := strings.Repeat("a", 255)
	target := strings.Repeat("a/", 2047) + "b"
	t.Run("pre-existing-cache", func(t *testing.T) {
		home := t.TempDir()
		s, err := launchService(t, ctx, exe, kernel, image, home, 0, 768, 1)
		if err != nil {
			t.Fatal(err)
		}
		healthy := s.connect(t)
		for _, tc := range []struct {
			entries []tar.Header
			want    string
		}{
			{[]tar.Header{{Name: component + "a/file"}}, "256-byte component"},
			{[]tar.Header{{Name: "alias", Typeflag: tar.TypeLink, Linkname: "nested/original"}, {Name: "nested/original", Typeflag: tar.TypeSymlink, Linkname: "../file"}}, "for \"alias\""},
		} {
			layer := testLayer(t, tc.entries...)
			img, err := mutate.AppendLayers(base, layer)
			if err != nil {
				t.Fatal(err)
			}
			reference := publishGuestImage(t, ctx, img)
			digest, err := img.Digest()
			if err != nil {
				t.Fatal(err)
			}
			cached := filepath.Join(fixtureHostCache(home), "rootfs-v3-"+digest.Algorithm+"-"+digest.Hex+".tar")
			raw, err := layer.Uncompressed()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(raw)
			raw.Close()
			if err != nil {
				t.Fatal(err)
			}
			for _, warm := range []bool{false, true} {
				if warm {
					if err := os.WriteFile(cached, data, 0400); err != nil {
						t.Fatal(err)
					}
				}
				for _, disk := range []uint64{0, 512} {
					_, err := launchService(t, ctx, exe, kernel, reference, home, disk, 768, 1)
					if err == nil || !strings.Contains(err.Error(), tc.want) {
						t.Fatalf("warm=%t disk=%d: %v", warm, disk, err)
					}
				}
				got, err := os.ReadFile(cached)
				if warm && (err != nil || !bytes.Equal(got, data)) || !warm && !os.IsNotExist(err) {
					t.Fatalf("unexpected cache state after rejection: %v", err)
				}
			}
		}
		if out, err := realGuestCommand(healthy, "id -u"); err != nil || out != "1000" {
			t.Fatalf("unrelated reader: %q, %v", out, err)
		}
	})

	for _, invalid := range []bool{false, true} {
		targetText := target
		if invalid {
			targetText += "c"
		}
		layer := testLayer(t, tar.Header{Name: "bound/" + component + "/data", Mode: 0644, Size: 1},
			tar.Header{Name: "bound/a/long", Typeflag: tar.TypeSymlink, Linkname: targetText},
			tar.Header{Name: "bound/b/copy", Typeflag: tar.TypeLink, Linkname: "bound/a/long"})
		img, err := mutate.AppendLayers(base, layer)
		if err != nil {
			t.Fatal(err)
		}
		reference := publishGuestImage(t, ctx, img)
		for _, disk := range []uint64{0, 512} {
			t.Run(fmt.Sprintf("disk-%d-invalid-%t", disk, invalid), func(t *testing.T) {
				home := t.TempDir()
				for range 2 {
					s, err := launchService(t, ctx, exe, kernel, reference, home, disk, 768, 1)
					if invalid {
						if err == nil || !strings.Contains(err.Error(), "bound/") || !strings.Contains(err.Error(), "4096") {
							t.Fatalf("invalid target admission: %v", err)
						}
						continue
					}
					if err != nil {
						t.Fatal(err)
					}
					client := s.connect(t)
					out, err := realGuestCommand(client, "cat /bound/"+component+"/data && readlink /bound/a/long && readlink /bound/b/copy && test \"$(stat -c %i /bound/a/long)\" = \"$(stat -c %i /bound/b/copy)\"")
					client.Close()
					if err != nil || out != "a"+target+"\n"+target {
						t.Fatalf("guest boundary entries: %d output bytes, %v", len(out), err)
					}
				}
			})
		}
	}
}
