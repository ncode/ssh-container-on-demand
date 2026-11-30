//go:build linux || (darwin && cgo)

package microvm

import (
	"errors"
	"fmt"
	"os"
	"runtime"
)

const mib = 1 << 20
const maxRootFSBytes = 1 << 30

type Resources struct {
	CPUs, MemoryMiB, DiskSizeMiB uint64
	RootInodes                   uint32
}

func rootFSSize(f *os.File) (uint64, error) {
	info, err := f.Stat()
	if err != nil {
		return 0, fmt.Errorf("cached root filesystem: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxRootFSBytes || info.Size()%512 != 0 {
		return 0, errors.New("invalid cached root filesystem archive")
	}
	return uint64(info.Size()), nil
}

func (r Resources) resolve(rootfsBytes uint64, maxConnections int) (Resources, error) {
	minCPU, maxCPU, platformMinMemory, maxMemory, source, err := hostResourceLimits()
	if err != nil {
		return Resources{}, err
	}
	if r.CPUs < minCPU || r.CPUs > maxCPU {
		return Resources{}, fmt.Errorf("microvm.cpus must be between %d and %d on this host", minCPU, maxCPU)
	}
	minMemory := max(uint64(512), platformMinMemory)
	if r.DiskSizeMiB == 0 {
		minMemory = max(minMemory, (2*rootfsBytes+256*mib+mib-1)/mib)
	} else {
		minDisk := (rootfsBytes+mib-1)/mib + 128
		if r.DiskSizeMiB < minDisk || r.DiskSizeMiB > 64*1024 {
			return Resources{}, fmt.Errorf("microvm.disk_size_mib must be 0 or between %d and %d for this image", minDisk, 64*1024)
		}
	}
	if r.MemoryMiB == 0 {
		r.MemoryMiB = minMemory
	}
	if runtime.GOOS != "linux" {
		maxConnections = 1 // Virtualization.framework reports the limit of one VM.
	}
	if err := validateGuestMemory(r.MemoryMiB, maxMemory, maxConnections, source); err != nil {
		return Resources{}, err
	}
	if r.MemoryMiB < minMemory {
		return Resources{}, fmt.Errorf("microvm.memory_mib must be 0 or between %d and %d with this image and disk setting", minMemory, maxMemory)
	}
	return r, nil
}

func validateGuestMemory(memory, ceiling uint64, maxConnections int, source string) error {
	if memory > ceiling {
		return fmt.Errorf("microvm.memory_mib requires %d MiB, effective maximum %d MiB (%s)", memory, ceiling, source)
	}
	if fit := ceiling / memory; uint64(maxConnections) > fit {
		return fmt.Errorf("--max-connections %d at %d MiB per guest exceeds the effective maximum %d MiB (%s); use at most %d connections", maxConnections, memory, ceiling, source, fit)
	}
	return nil
}
