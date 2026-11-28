//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"runtime"
)

type ramRootPlan struct {
	data, names, aliases, metadata uint64
}

func guestPageSize(kernel string) (uint64, error) {
	if runtime.GOARCH == "amd64" {
		return 4096, nil
	}
	f, err := os.Open(kernel)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	var hdr [64]byte
	if _, err := io.ReadFull(f, hdr[:]); err != nil {
		return 0, err
	}
	if string(hdr[56:60]) != "ARM\x64" {
		return 0, errors.New("expected ARM64 Image header")
	}
	// Unspecified ARM64 Image flags allow a 64 KiB guest page.
	return [4]uint64{65536, 4096, 16384, 65536}[(binary.LittleEndian.Uint64(hdr[24:])>>1)&3], nil
}

func planRAMRoot(filename string, page uint64) (ramRootPlan, error) {
	var plan ramRootPlan
	if page != 4096 && page != 16384 && page != 65536 {
		return plan, errors.New("unsupported guest page size")
	}
	f, err := os.Open(filename)
	if err != nil {
		return plan, err
	}
	defer f.Close()
	r := tar.NewReader(f)
	dirs := map[string]bool{".": true}
	// Include the mount root. tmpfs also charges hard-link directory entries.
	plan.names = 1
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return plan, err
		}
		name := path.Clean(h.Name)
		if name == "." {
			continue
		}
		for dir := path.Dir(name); !dirs[dir]; dir = path.Dir(dir) {
			dirs[dir] = true
			plan.names++
			plan.metadata += uint64(len(path.Base(dir)))
		}
		if h.Typeflag == tar.TypeDir {
			if dirs[name] {
				continue
			}
			dirs[name] = true
		}
		plan.names++
		plan.metadata += uint64(len(path.Base(name)))
		var bytes uint64
		switch h.Typeflag {
		case tar.TypeReg, tar.TypeRegA:
			bytes = uint64(h.Size)
		case tar.TypeSymlink:
			bytes = uint64(len(h.Linkname)) + 1
		case tar.TypeLink:
			plan.aliases++
		case tar.TypeDir:
		default:
			return plan, fmt.Errorf("unsupported OCI tar entry type %d", h.Typeflag)
		}
		// A supported archive has at most 1 GiB including headers.
		if bytes > maxRootFSBytes || plan.names > maxRootFSBytes/512 {
			return plan, errors.New("RAM root exceeds archive limits")
		}
		plan.data += (bytes + page - 1) &^ (page - 1)
	}
	return plan, nil
}

func (p ramRootPlan) resolve(r Resources, archiveSize uint64) (Resources, error) {
	// Leave room for account files and ordinary writes, and for kernel/guest startup.
	if archiveSize > maxRootFSBytes || p.aliases > p.names || p.data > math.MaxInt64/4 || p.names > maxRootFSBytes/512 || p.metadata > maxRootFSBytes {
		return r, errors.New("RAM root exceeds capacity limits")
	}
	quota := p.names + max(uint64(1024), p.names/8)
	data := p.data + 32*mib
	minimum := (256*mib + data + p.metadata + (quota-p.aliases)*2048 + p.aliases*512 + mib - 1) / mib
	minimum = max(minimum, 2*((data+mib-1)/mib))
	minimum = max(minimum, (2*archiveSize+256*mib+mib-1)/mib, 512)
	if r.MemoryMiB == 0 {
		r.MemoryMiB = minimum
	}
	if r.MemoryMiB < minimum {
		return r, fmt.Errorf("microvm.memory_mib %d needs at least %d MiB for %d tmpfs data bytes and %d inode slots", r.MemoryMiB, minimum, data, quota)
	}
	r, err := r.resolve(archiveSize)
	if err != nil {
		return r, fmt.Errorf("RAM root requires %d MiB for data and inode capacity: %w", minimum, err)
	}
	// Match or exceed the normal inode allowance on a 4 KiB-page guest.
	r.RootInodes = uint32(max(quota, min(uint64(math.MaxUint32), r.MemoryMiB*128)))
	return r, nil
}

func (r Resources) tmpfsCommandLine() (string, error) {
	if r.DiskSizeMiB != 0 {
		return "", nil
	}
	if r.MemoryMiB < 512 || r.RootInodes == 0 {
		return "", errors.New("missing tmpfs capacity")
	}
	return fmt.Sprintf(" sshvm.tmpfs_mib=%d sshvm.tmpfs_inodes=%d", r.MemoryMiB/2, r.RootInodes), nil
}
