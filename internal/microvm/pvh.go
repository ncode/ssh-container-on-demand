//go:build linux || (darwin && cgo)

package microvm

import (
	"debug/elf"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

func validatePVH(r io.ReaderAt, size int64) error {
	f, err := elf.NewFile(r)
	if err != nil {
		return fmt.Errorf("read PVH ELF headers: %w", err)
	}
	for i, p := range f.Progs {
		if p.Type != elf.PT_LOAD || p.Filesz == 0 {
			continue
		}
		// Subtract only after proving the offset fits the opened file.
		if p.Filesz > p.Memsz || p.Off > uint64(size) || p.Filesz > uint64(size)-p.Off {
			return fmt.Errorf("invalid PVH load extent in segment %d (offset %d, file bytes %d, memory bytes %d, kernel bytes %d)", i, p.Off, p.Filesz, p.Memsz, size)
		}
	}
	// Cloud Hypervisor passes HIGH_RAM_START to the ELF loader before it selects the PVH entry.
	if f.Entry < 1<<20 {
		return fmt.Errorf("PVH ELF entry %#x is below the 1 MiB high-memory boundary", f.Entry)
	}
	if !hasPVHEntry(f) {
		return errors.New("missing or invalid PVH physical entry")
	}
	return nil
}

// Cloud Hypervisor boots an x86 ELF at the physical address in its Xen PVH note.
func hasPVHEntry(f *elf.File) bool {
	if f.Class != elf.ELFCLASS64 || f.Machine != elf.EM_X86_64 || f.Data != elf.ELFDATA2LSB {
		return false
	}
	var entry uint64
	var found bool
segments:
	for _, p := range f.Progs {
		if p.Type != elf.PT_NOTE {
			continue
		}
		if p.Filesz > math.MaxInt64 {
			return false
		}
		// Each PT_NOTE replaces the previous segment's PVH boot capability.
		found = false
		for off := int64(0); off < int64(p.Filesz); {
			var h [12]byte
			if _, err := p.ReadAt(h[:], off); err != nil {
				return false
			}
			namesz := int64(binary.LittleEndian.Uint32(h[:]))
			descsz := int64(binary.LittleEndian.Uint32(h[4:]))
			step := int64(12) + ((namesz + 3) &^ 3) + ((descsz + 3) &^ 3)
			if step > int64(p.Filesz)-off {
				return false
			}
			if namesz == 4 && (descsz == 4 || descsz == 8) && binary.LittleEndian.Uint32(h[8:]) == 18 {
				var note [12]byte
				if _, err := p.ReadAt(note[:4+descsz], off+12); err != nil {
					return false
				}
				if string(note[:4]) == "Xen\x00" && binary.LittleEndian.Uint32(note[8:]) == 0 {
					entry = uint64(binary.LittleEndian.Uint32(note[4:]))
					found = true
					continue segments
				}
			}
			off += step
		}
	}
	if found {
		// Linux may place its physical startup code in an RW init segment.
		for _, code := range f.Progs {
			if code.Type == elf.PT_LOAD && entry >= code.Paddr && entry-code.Paddr < min(code.Filesz, code.Memsz) {
				var b [1]byte
				_, err := code.ReadAt(b[:], int64(entry-code.Paddr))
				return err == nil
			}
		}
	}
	return false
}
