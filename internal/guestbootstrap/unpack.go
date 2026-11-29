/*
Copyright © 2020 Juliano Martinez <juliano@martinez.io>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package main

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
	"sort"
	"time"

	"github.com/ncode/ssh-container-on-demand/internal/guestconfig"
)

type directoryMetadata struct {
	uid, gid int
	mode     os.FileMode
	modTime  time.Time
}

// finalizeRootFS runs after the unprivileged extractor exits and before SSH starts.
func finalizeRootFS(src io.Reader, dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	reader := tar.NewReader(src)
	dirs := make(map[string]directoryMetadata)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := path.Clean(header.Name)
		if name == "." && header.Typeflag == tar.TypeDir {
			continue
		}
		if name == "." || !fs.ValidPath(name) {
			return fmt.Errorf("invalid tar path %q", header.Name)
		}
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			if _, exists := dirs[parent]; exists {
				break
			}
			dirs[parent] = directoryMetadata{mode: 0755}
		}
		if header.Typeflag == tar.TypeLink {
			continue // The data-bearing entry owns the metadata for the shared inode.
		}
		if !guestconfig.ValidOwnership(header.Uid, header.Gid) {
			return fmt.Errorf("invalid numeric ownership for %q", name)
		}
		mode := os.FileMode(header.Mode) & os.ModePerm
		switch header.Typeflag {
		case tar.TypeDir:
			if header.Mode&01000 != 0 {
				mode |= os.ModeSticky
			}
			dirs[name] = directoryMetadata{uid: header.Uid, gid: header.Gid, mode: mode, modTime: header.ModTime}
		case tar.TypeReg, tar.TypeRegA, tar.TypeSymlink:
			if err := root.Lchown(name, header.Uid, header.Gid); err != nil {
				return fmt.Errorf("restore ownership for %q: %w", name, err)
			}
			if header.Typeflag != tar.TypeSymlink {
				if err := root.Chmod(name, mode); err != nil {
					return fmt.Errorf("restore mode for %q: %w", name, err)
				}
				if err := root.Chtimes(name, time.Time{}, header.ModTime); err != nil {
					return fmt.Errorf("restore mtime for %q: %w", name, err)
				}
			}
		default:
			return fmt.Errorf("unsupported OCI tar entry type %d for %q", header.Typeflag, name)
		}
	}
	names := slices.Collect(maps.Keys(dirs))
	sort.Slice(names, func(i, j int) bool { return len(names[i]) > len(names[j]) })
	for _, name := range names {
		info, err := root.Lstat(name)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("guest path %q must be a directory", name)
		}
		metadata := dirs[name]
		if err := root.Lchown(name, metadata.uid, metadata.gid); err != nil {
			return fmt.Errorf("restore directory ownership for %q: %w", name, err)
		}
		if err := root.Chmod(name, metadata.mode); err != nil {
			return fmt.Errorf("restore directory mode for %q: %w", name, err)
		}
		if !metadata.modTime.IsZero() {
			if err := root.Chtimes(name, time.Time{}, metadata.modTime); err != nil {
				return fmt.Errorf("restore directory mtime for %q: %w", name, err)
			}
		}
	}
	return nil
}

type hardLink struct {
	name, target string
}

func unpackRootFS(src io.Reader, dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	reader := tar.NewReader(src)
	dirs := make(map[string]os.FileMode)
	var links []hardLink
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := path.Clean(header.Name)
		if name == "." && header.Typeflag == tar.TypeDir {
			continue
		}
		if name == "." || !fs.ValidPath(name) {
			return fmt.Errorf("invalid tar path %q", header.Name)
		}
		if err := root.MkdirAll(path.Dir(name), 0755); err != nil {
			return err
		}
		mode := os.FileMode(header.Mode) & 0777
		switch header.Typeflag {
		case tar.TypeDir:
			err = root.MkdirAll(name, 0755)
			dirs[name] = mode
		case tar.TypeReg, tar.TypeRegA:
			err = writeRegular(root, name, mode, reader)
		case tar.TypeSymlink:
			err = root.Symlink(header.Linkname, name)
		case tar.TypeLink:
			target := path.Clean(header.Linkname)
			if target == "." || !fs.ValidPath(target) {
				return fmt.Errorf("invalid hard-link target %q", header.Linkname)
			}
			links = append(links, hardLink{name, target})
		default:
			return fmt.Errorf("unsupported OCI tar entry type %d for %q", header.Typeflag, name)
		}
		if err != nil {
			return fmt.Errorf("extract %s: %w", name, err)
		}
	}
	if err := materializeLinks(links, root.Link); err != nil {
		return err
	}
	names := make([]string, 0, len(dirs))
	for name := range dirs {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return len(names[i]) > len(names[j]) })
	for _, name := range names {
		if err := root.Chmod(name, dirs[name]); err != nil {
			return err
		}
	}
	return nil
}

func writeRegular(root *os.Root, name string, mode os.FileMode, reader io.Reader) error {
	out, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, reader); err != nil {
		return err
	}
	if err := out.Chmod(mode); err != nil {
		return err
	}
	return out.Close()
}

func materializeLinks(links []hardLink, linkFile func(string, string) error) error {
	// Retry a missing target only when another archive entry has created it.
	waiting := make(map[string][]hardLink)
	for len(links) > 0 {
		link := links[0]
		links = links[1:]
		if err := linkFile(link.target, link.name); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				waiting[link.target] = append(waiting[link.target], link)
				continue
			}
			return fmt.Errorf("link %s: %w", link.name, err)
		}
		links = append(links, waiting[link.name]...)
		delete(waiting, link.name)
	}
	for target, pending := range waiting {
		return fmt.Errorf("unresolved hard link %s to %s", pending[0].name, target)
	}
	return nil
}
