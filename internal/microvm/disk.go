//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path"

	"github.com/diskfs/go-diskfs/backend/file"
	"github.com/diskfs/go-diskfs/filesystem/ext4"
)

const reservedDiskInodes = 32
const maxExt4Links = 65000

type rootDiskPlan struct {
	inodes uint32
	blocks uint64
}

func planRootDisk(filename string, sizeMiB uint64) (rootDiskPlan, error) {
	image, err := os.Open(filename)
	if err != nil {
		return rootDiskPlan{}, err
	}
	defer image.Close()
	blockSize := uint64(4096)
	if sizeMiB < 512 {
		blockSize = 1024
	}
	reader := tar.NewReader(image)
	directories := map[string]uint64{".": 24}
	aliases := make(map[string]uint32)
	plan := rootDiskPlan{inodes: reservedDiskInodes + 8, blocks: 16}
	round := func(n uint64) uint64 { return (n + blockSize - 1) / blockSize }
	addName := func(name string) {
		alignedNameBytes := (len(path.Base(name)) + 3) &^ 3
		directories[path.Dir(name)] += uint64(8 + alignedNameBytes)
	}
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return rootDiskPlan{}, err
		}
		name := path.Clean(header.Name)
		if name == "." {
			continue
		}
		for parent := path.Dir(name); directories[parent] == 0; parent = path.Dir(parent) {
			directories[parent] = 24
			addName(parent)
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if directories[name] == 0 {
				directories[name] = 24
				addName(name)
			}
		case tar.TypeReg, tar.TypeRegA, tar.TypeSymlink, tar.TypeLink:
			addName(name)
			if header.Typeflag == tar.TypeLink {
				// Flattened aliases name the data-bearing entry, which can appear later.
				target := path.Clean(header.Linkname)
				aliases[target]++
				if names := aliases[target] + 1; names > maxExt4Links {
					return rootDiskPlan{}, fmt.Errorf("microvm.disk_size_mib %d: ext4 inode %q requires %d names (limit %d)", sizeMiB, target, names, maxExt4Links)
				}
				continue
			}
			plan.inodes++
			if header.Typeflag == tar.TypeSymlink && len(header.Linkname) >= 60 {
				bytes := uint64(len(header.Linkname)) + 1
				if bytes > blockSize {
					return rootDiskPlan{}, fmt.Errorf("microvm.disk_size_mib %d: ext4 symlink %q requires %d bytes (block limit %d)", sizeMiB, name, bytes, blockSize)
				}
				plan.blocks += round(bytes)
			}
			if header.Size > 0 {
				dataBlocks := round(uint64(header.Size))
				plan.blocks += dataBlocks
				// Four extents fit in the inode. Larger files may need extent blocks.
				if dataBlocks > 4 {
					plan.blocks += (dataBlocks + 63) / 64
				}
			}
		default:
			return rootDiskPlan{}, fmt.Errorf("unsupported OCI tar entry type %d for %q", header.Typeflag, name)
		}
	}
	plan.inodes += uint32(len(directories))
	for _, bytes := range directories {
		// Budget for the directory index and partially filled leaf blocks.
		plan.blocks += round(bytes * 2)
	}
	return plan, nil
}

func (p rootDiskPlan) validate(sizeMiB uint64) (err error) {
	disk, err := openDiskProbe()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, disk.Close()) }()
	if err := formatRootDisk(disk, int64(sizeMiB)*mib, p.inodes); err != nil {
		return fmt.Errorf("microvm.disk_size_mib %d cannot format ext4 for %d inodes: %w", sizeMiB, p.inodes, err)
	}
	blocks, inodes, err := rootDiskCapacity(disk)
	if err != nil {
		return fmt.Errorf("verify ext4 capacity: %w", err)
	}
	if blocks < p.blocks || inodes < p.inodes-reservedDiskInodes {
		return fmt.Errorf("microvm.disk_size_mib %d provides %d free blocks and %d free inodes, requires %d blocks and %d inodes",
			sizeMiB, blocks, inodes, p.blocks, p.inodes-reservedDiskInodes)
	}
	return nil
}

// Unlink the empty probe before the formatter allocates any blocks.
func openDiskProbe() (*os.File, error) {
	disk, err := os.CreateTemp("", "sshvm-ext4-*")
	if err != nil {
		return nil, err
	}
	if err := os.Remove(disk.Name()); err != nil {
		return nil, errors.Join(err, disk.Close())
	}
	return disk, nil
}

func rootDiskCapacity(disk *os.File) (blocks uint64, inodes uint32, err error) {
	var sb [1024]byte
	if _, err := disk.ReadAt(sb[:], 1024); err != nil {
		return 0, 0, err
	}
	if binary.LittleEndian.Uint16(sb[0x38:]) != 0xef53 {
		return 0, 0, fmt.Errorf("missing ext4 superblock")
	}
	free := uint64(binary.LittleEndian.Uint32(sb[0x0c:]))
	reserved := uint64(binary.LittleEndian.Uint32(sb[0x08:]))
	return free - min(free, reserved), binary.LittleEndian.Uint32(sb[0x10:]), nil
}

func createRootDisk(path string, size int64, inodes uint32) (err error) {
	image, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, image.Close()) }()
	return formatRootDisk(image, size, inodes)
}

func formatRootDisk(image *os.File, size int64, inodes uint32) error {
	if size <= 0 {
		return errors.New("ext4 disk size must be positive")
	}
	if err := image.Truncate(size); err != nil {
		return err
	}
	// Retain the normal inode density for images that need fewer inodes.
	inodes = max(inodes, uint32(size/ext4.DefaultInodeRatio))
	if _, err := ext4.Create(file.New(image, false), size, 0, 512, &ext4.Params{InodeCount: inodes}); err != nil {
		return fmt.Errorf("format private ext4 disk: %w", err)
	}
	return nil
}
