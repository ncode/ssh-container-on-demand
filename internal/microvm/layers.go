//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	v1 "github.com/google/go-containerregistry/pkg/v1"
)

type imageEntry struct {
	header tar.Header
	layer  int
}

func exportRootFS(img v1.Image, filename string) error {
	layers, err := img.Layers()
	if err != nil {
		return err
	}
	files := make(map[string]*imageEntry)
	for i, layer := range layers {
		if err := mergeImageLayer(layer, i, files); err != nil {
			return fmt.Errorf("apply OCI layer %d: %w", i+1, err)
		}
	}
	out, err := os.OpenFile(filename, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = errors.Join(writeImageTar(out, files, layers), out.Close())
	if err != nil {
		return errors.Join(err, os.Remove(filename))
	}
	return nil
}

func mergeImageLayer(layer v1.Layer, index int, files map[string]*imageEntry) error {
	stream, err := layer.Uncompressed()
	if err != nil {
		return err
	}
	defer stream.Close()
	additions := make(map[string]*imageEntry)
	deleted := make(map[string]bool)
	opaque := make(map[string]bool)
	reader := tar.NewReader(stream)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := path.Clean(header.Name)
		if !fs.ValidPath(name) || name == "." && header.Typeflag != tar.TypeDir {
			return fmt.Errorf("invalid OCI path %q", header.Name)
		}
		base, dir := path.Base(name), path.Dir(name)
		if base == ".wh..wh..opq" {
			opaque[dir] = true
			continue
		}
		if target, found := strings.CutPrefix(base, ".wh."); found {
			if target == "" || target == "." || target == ".." {
				return fmt.Errorf("invalid OCI whiteout %q", name)
			}
			deleted[path.Join(dir, target)] = true
			continue
		}
		if header.Typeflag == tar.TypeSymlink && !path.IsAbs(header.Linkname) &&
			!fs.ValidPath(path.Join(dir, header.Linkname)) {
			continue
		}
		if _, exists := additions[name]; exists {
			return fmt.Errorf("duplicate OCI path %q", name)
		}
		additions[name] = &imageEntry{header: *header, layer: index}
	}
	// Read to EOF so the registry client's verifying reader checks the layer digest.
	if _, err := io.Copy(io.Discard, stream); err != nil {
		return err
	}
	for name := range files {
		if deleted[name] || hiddenByLayer(name, additions, deleted, opaque) {
			delete(files, name)
		}
	}
	maps.Copy(files, additions)
	for name, entry := range additions {
		if entry.header.Typeflag == tar.TypeLink {
			if _, err := resolveImageLink(files, name); err != nil {
				return err
			}
		}
	}
	return nil
}

func hiddenByLayer(name string, additions map[string]*imageEntry, deleted, opaque map[string]bool) bool {
	for name != "." {
		name = path.Dir(name)
		entry := additions[name]
		if deleted[name] || opaque[name] || entry != nil && entry.header.Typeflag != tar.TypeDir {
			return true
		}
	}
	return false
}

func resolveImageLink(files map[string]*imageEntry, name string) (*imageEntry, error) {
	seen := make(map[string]bool)
	var links []string
	target := name
	for {
		entry := files[target]
		if entry == nil || entry.header.Typeflag == tar.TypeDir || seen[target] {
			return nil, fmt.Errorf("unresolved OCI hard link %q to %q", name, target)
		}
		if entry.header.Typeflag != tar.TypeLink {
			for _, alias := range links {
				files[alias] = entry
			}
			return entry, nil
		}
		seen[target] = true
		links = append(links, target)
		target = path.Clean(entry.header.Linkname)
		if target == "." || !fs.ValidPath(target) {
			return nil, fmt.Errorf("invalid OCI hard-link target %q", target)
		}
	}
}

func writeImageTar(out io.Writer, files map[string]*imageEntry, layers []v1.Layer) error {
	limited := &archiveWriter{out: out, available: maxRootFSBytes}
	writer := tar.NewWriter(limited)
	names := make(map[*imageEntry]string)
	payloads := make([]map[string]string, len(layers))
	for _, name := range slices.Sorted(maps.Keys(files)) {
		entry := files[name]
		if first, linked := names[entry]; linked {
			header := &tar.Header{Name: name, Linkname: first, Typeflag: tar.TypeLink, Format: tar.FormatPAX}
			if err := writer.WriteHeader(header); err != nil {
				return err
			}
			continue
		}
		names[entry] = name
		if entry.header.Size > 0 {
			if payloads[entry.layer] == nil {
				payloads[entry.layer] = make(map[string]string)
			}
			payloads[entry.layer][path.Clean(entry.header.Name)] = name
			continue
		}
		header := entry.header
		header.Name, header.Format = name, tar.FormatPAX
		if err := writer.WriteHeader(&header); err != nil {
			return err
		}
	}
	for i, entries := range payloads {
		if len(entries) != 0 {
			if err := writeLayerPayloads(writer, layers[i], entries); err != nil {
				return fmt.Errorf("write OCI layer %d payloads: %w", i+1, err)
			}
		}
	}
	return writer.Close()
}

// Reopen only layers with surviving payloads and stream them into the capped archive.
func writeLayerPayloads(writer *tar.Writer, layer v1.Layer, entries map[string]string) error {
	stream, err := layer.Uncompressed()
	if err != nil {
		return err
	}
	defer stream.Close()
	reader := tar.NewReader(stream)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := path.Clean(header.Name)
		if target, ok := entries[name]; ok {
			header.Name, header.Format = target, tar.FormatPAX
			if err := writer.WriteHeader(header); err != nil {
				return err
			}
			if _, err := io.Copy(writer, reader); err != nil {
				return err
			}
			delete(entries, name)
		}
	}
	if len(entries) != 0 {
		return errors.New("OCI layer is missing indexed payloads")
	}
	_, err = io.Copy(io.Discard, stream)
	return err
}

type archiveWriter struct {
	out       io.Writer
	available int
}

func (w *archiveWriter) Write(data []byte) (int, error) {
	if len(data) > w.available {
		return 0, errors.New("OCI root filesystem exceeds 1 GiB")
	}
	n, err := w.out.Write(data)
	w.available -= n
	return n, err
}
