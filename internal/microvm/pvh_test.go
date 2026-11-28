//go:build linux || (darwin && cgo)

package microvm

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"testing"
)

func TestPVHKernel(t *testing.T) {
	for _, tc := range []struct {
		name               string
		typ, entry, length uint32
		want               bool
	}{
		{"stripped kernel", 18, 0x1000, 20, true}, {"ordinary executable", 0, 0, 0, false}, {"unrelated note", 3, 0x1000, 20, false}, {"truncated", 18, 0x1000, 18, false}, {"outside code", 18, 0x2000, 20, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var data bytes.Buffer
			header := elf.Header64{Type: uint16(elf.ET_EXEC), Machine: uint16(elf.EM_X86_64), Version: 1, Phoff: 64, Ehsize: 64, Phentsize: 56, Phnum: 2}
			copy(header.Ident[:], "\x7fELF\x02\x01\x01")
			put := func(v any) {
				if err := binary.Write(&data, binary.LittleEndian, v); err != nil {
					t.Fatal(err)
				}
			}
			put(header)
			put(elf.Prog64{Type: uint32(elf.PT_LOAD), Flags: uint32(elf.PF_R | elf.PF_W), Paddr: 0x1000, Filesz: 64, Memsz: 64})
			put(elf.Prog64{Type: uint32(elf.PT_NOTE), Off: 176, Filesz: uint64(16 + tc.length), Align: 4})
			put([4]uint32{4, 0, 3, 1})
			put([5]uint32{4, 4, tc.typ, 0x6e6558, tc.entry})
			f, err := elf.NewFile(bytes.NewReader(data.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			if hasPVHEntry(f) != tc.want {
				t.Errorf("unexpected PVH validation for %s", tc.name)
			}
		})
	}
}
