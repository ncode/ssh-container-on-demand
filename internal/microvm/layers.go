//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/ncode/ssh-container-on-demand/internal/guestconfig"
)

const maxIndexEntries = 200_000
const maxIndexBytes = 256 << 20

type imageEntry struct {
	header tar.Header
	layer  int
}

func exportRootFS(ctx context.Context, img v1.Image, out io.Writer) error {
	layers, err := img.Layers()
	if err != nil {
		return err
	}
	files := make(map[string]*imageEntry)
	for i, layer := range layers {
		if err := mergeImageLayer(ctx, layer, i, files, indexBudget{maxIndexEntries, maxIndexBytes}); err != nil {
			return fmt.Errorf("apply OCI layer %d (metadata limits %d entries, %d MiB): %w", i+1, maxIndexEntries, maxIndexBytes>>20, err)
		}
	}
	if err := validateFinalEntries(ctx, files); err != nil {
		return err
	}
	return writeImageTar(ctx, out, files, layers)
}

// The fixed charge covers the entry, map slots and temporary link/export indexes.
type indexBudget struct {
	entries int
	bytes   int64
}

func (b *indexBudget) take(name string, h *tar.Header) error {
	if b.entries <= 0 {
		return errors.New("OCI metadata entry limit exceeded")
	}
	charge := int64(1024) + 4*int64(len(name))
	if h != nil {
		charge += int64(len(h.Name) + len(h.Linkname) + len(h.Uname) + len(h.Gname))
		for _, records := range []map[string]string{h.PAXRecords, h.Xattrs} {
			for k, v := range records {
				charge += 128 + int64(len(k)) + int64(len(v))
			}
		}
	}
	if charge > b.bytes {
		return errors.New("OCI metadata byte limit exceeded")
	}
	b.entries--
	b.bytes -= charge
	return nil
}

func mergeImageLayer(ctx context.Context, layer v1.Layer, index int, files map[string]*imageEntry, budget indexBudget) error {
	// Recount surviving names and distinct headers. Deleted names and resolved
	// link records from the previous layer no longer occupy the index.
	seen := make(map[*imageEntry]bool)
	for name, entry := range files {
		var h *tar.Header
		if !seen[entry] {
			h = &entry.header
			seen[entry] = true
		}
		if err := budget.take(name, h); err != nil {
			return err
		}
	}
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
		if err := ctx.Err(); err != nil {
			return err
		}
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
		if err := budget.take(name, header); err != nil {
			return err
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
		if err := validateSymlink(name, header); err != nil {
			return err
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

	for dir := range opaque {
		if err := ensureImageDirs(files, dir, index, &budget); err != nil {
			return err
		}
	}
	for name := range additions {
		if err := ensureImageDirs(files, path.Dir(name), index, &budget); err != nil {
			return err
		}
	}
	for name, entry := range additions {
		if entry.header.Typeflag == tar.TypeLink {
			if _, err := resolveImageLink(ctx, files, name); err != nil {
				return err
			}
		}
	}
	return nil
}

func ensureImageDirs(files map[string]*imageEntry, dir string, layer int, budget *indexBudget) error {
	for dir != "." {
		if entry := files[dir]; entry != nil {
			if entry.header.Typeflag != tar.TypeDir {
				return fmt.Errorf("OCI parent %q is not a directory", dir)
			}
			break
		}
		if err := budget.take(dir, nil); err != nil {
			return err
		}
		files[dir] = &imageEntry{header: tar.Header{Name: dir, Typeflag: tar.TypeDir, Mode: 0755}, layer: layer}
		dir = path.Dir(dir)
	}
	return nil
}

func validateFinalEntries(ctx context.Context, files map[string]*imageEntry) error {
	for name, entry := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		switch entry.header.Typeflag {
		case tar.TypeDir, tar.TypeReg, tar.TypeRegA, tar.TypeSymlink:
			// Hard links already point to their data-bearing entry.
		default:
			return fmt.Errorf("unsupported OCI tar entry type %d for %q", entry.header.Typeflag, name)
		}
		if name != "." && !guestconfig.ValidOwnership(entry.header.Uid, entry.header.Gid) {
			return fmt.Errorf("invalid numeric ownership for %q (uid %d, gid %d)", name, entry.header.Uid, entry.header.Gid)
		}
		// The index includes every implicit directory as a separate entry.
		if n := len(path.Base(name)); n > 255 {
			return fmt.Errorf("OCI path %q has a %d-byte component (limit 255)", name, n)
		}
		if err := validateSymlink(name, &entry.header); err != nil {
			return err
		}
	}
	return nil
}

func validateSymlink(name string, h *tar.Header) error {
	if h.Typeflag != tar.TypeSymlink {
		return nil
	}
	if h.Linkname == "" {
		return fmt.Errorf("empty symlink target for %q", name)
	}
	if !path.IsAbs(h.Linkname) && !fs.ValidPath(path.Join(path.Dir(name), h.Linkname)) {
		return fmt.Errorf("unsupported relative symlink target %q for %q", h.Linkname, name)
	}
	return nil
}

// The exporter writes two zero blocks. Only tar.Reader may signal a clean EOF.
type cachedTarInput struct{ *io.SectionReader }

func (r cachedTarInput) Read(p []byte) (int, error) {
	n, err := r.SectionReader.Read(p)
	if err == io.EOF {
		err = fmt.Errorf("truncated cached tar: %w", io.ErrUnexpectedEOF)
	}
	return n, err
}

// Flattened archives can contain forward hard links, including in older caches.
func readFinalArchive(ctx context.Context, f io.ReaderAt) (map[string]*imageEntry, error) {
	files := make(map[string]*imageEntry)
	budget := indexBudget{maxIndexEntries, maxIndexBytes}
	reader := tar.NewReader(cachedTarInput{io.NewSectionReader(f, 0, maxRootFSBytes)})
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		h, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		name := path.Clean(h.Name)
		if !fs.ValidPath(name) || name == "." && h.Typeflag != tar.TypeDir {
			return nil, fmt.Errorf("invalid OCI path %q", h.Name)
		}
		if err := budget.take(name, h); err != nil {
			return nil, err
		}
		if files[name] != nil {
			return nil, fmt.Errorf("duplicate OCI path %q", name)
		}
		h.Name = name
		files[name] = &imageEntry{header: *h}
	}
	for name, entry := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := ensureImageDirs(files, path.Dir(name), 0, &budget); err != nil {
			return nil, err
		}
		if entry.header.Typeflag == tar.TypeLink {
			if _, err := resolveImageLink(ctx, files, name); err != nil {
				return nil, err
			}
		}
	}
	return files, validateFinalEntries(ctx, files)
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

func resolveImageLink(ctx context.Context, files map[string]*imageEntry, name string) (*imageEntry, error) {
	seen := make(map[string]bool)
	var links []string
	target := name
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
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

func writeImageTar(ctx context.Context, out io.Writer, files map[string]*imageEntry, layers []v1.Layer) error {
	limited := &archiveWriter{out: out, available: maxRootFSBytes}
	writer := tar.NewWriter(limited)
	names := make(map[*imageEntry]string)
	payloads := make(map[int]map[string]string)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if err := ctx.Err(); err != nil {
			return err
		}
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
	for i := range layers {
		entries := payloads[i]
		if len(entries) != 0 {
			if err := writeLayerPayloads(ctx, writer, layers[i], entries); err != nil {
				return fmt.Errorf("write OCI layer %d payloads: %w", i+1, err)
			}
		}
	}
	return writer.Close()
}

// Reopen only layers with surviving payloads and stream them into the capped archive.
func writeLayerPayloads(ctx context.Context, writer *tar.Writer, layer v1.Layer, entries map[string]string) error {
	stream, err := layer.Uncompressed()
	if err != nil {
		return err
	}
	defer stream.Close()
	reader := tar.NewReader(stream)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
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
