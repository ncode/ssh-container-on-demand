//go:build linux || (darwin && cgo)

package microvm

import (
	"bytes"
	"context"
	"debug/elf"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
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
			header := elf.Header64{Type: uint16(elf.ET_EXEC), Machine: uint16(elf.EM_X86_64), Version: 1, Entry: 1 << 20, Phoff: 64, Ehsize: 64, Phentsize: 56, Phnum: 2}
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

func loadFixture(t *testing.T, extra elf.Prog64, beforeNote, truncatedEntry bool) []byte {
	t.Helper()
	// Three program headers, one 20-byte note, and 16 physical entry bytes.
	const noteOffset = 64 + 3*56
	const payload = noteOffset + 20
	header := elf.Header64{Type: uint16(elf.ET_EXEC), Machine: uint16(elf.EM_X86_64), Version: 1, Entry: 1 << 20, Phoff: 64, Ehsize: 64, Phentsize: 56, Phnum: 3}
	copy(header.Ident[:], "\x7fELF\x02\x01\x01")
	entry := elf.Prog64{Type: uint32(elf.PT_LOAD), Flags: uint32(elf.PF_R | elf.PF_W), Paddr: 0x1000, Off: payload, Filesz: 16, Memsz: 32}
	if truncatedEntry {
		entry.Filesz, entry.Memsz = 4096, 4096
	}
	note := elf.Prog64{Type: uint32(elf.PT_NOTE), Off: noteOffset, Filesz: 20, Align: 4}
	ph := []elf.Prog64{entry, note, extra}
	if beforeNote {
		ph[1], ph[2] = ph[2], ph[1]
	}
	var data bytes.Buffer
	for _, v := range []any{header, ph, [5]uint32{4, 4, 18, 0x6e6558, 0x1000}, [16]byte{}} {
		if err := binary.Write(&data, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	return data.Bytes()
}

func TestPVHLoadExtents(t *testing.T) {
	const end = 64 + 3*56 + 20 + 16
	for _, tc := range []struct {
		name                     string
		off, filesz, memsz       uint64
		before, truncated, valid bool
	}{
		{"exact EOF", end - 1, 1, 1, false, false, true},
		{"memory only", end + 128, 0, 1024, false, false, true},
		{"truncated entry", 0, 0, 0, false, true, false},
		{"other load before note", end - 1, 2, 2, true, false, false},
		{"other load after note", end, 1, 1, false, false, false},
		{"file exceeds memory", 0, 2, 1, false, false, false},
		{"end overflows signed offset", 1<<63 - 1, 2, 2, false, false, false},
		{"unrepresentable start", 1 << 63, 8, 8, false, false, false},
		{"wraparound", ^uint64(0) - 1, 8, 8, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := loadFixture(t, elf.Prog64{Type: uint32(elf.PT_LOAD), Off: tc.off, Filesz: tc.filesz, Memsz: tc.memsz}, tc.before, tc.truncated)
			err := validatePVH(bytes.NewReader(data), int64(len(data)))
			if (err == nil) != tc.valid {
				t.Errorf("invalid acceptance for %s", tc.name)
			}
		})
	}
}

func TestPackagedKernelPreflight(t *testing.T) {
	binary, kernel := os.Getenv("SSHVM_TEST_BINARY"), os.Getenv("SSHVM_TEST_KERNEL")
	if binary == "" {
		t.Skip("requires packaged service")
	}
	if kernel == "" {
		t.Fatal("missing control kernel")
	}
	var requests atomic.Int32
	registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1); http.NotFound(w, r) }))
	defer registry.Close()
	dir := t.TempDir()
	partial := filepath.Join(dir, "partial")
	data := make([]byte, 64)
	copy(data[56:], "ARM\x64")
	want := "payload"
	if runtime.GOARCH == "amd64" {
		data = loadFixture(t, elf.Prog64{}, false, true)
		want = "invalid PVH load extent"
	}
	if err := os.WriteFile(partial, data, 0600); err != nil {
		t.Fatal(err)
	}
	for _, candidate := range []string{partial, kernel} {
		config := filepath.Join(dir, "config.json")
		writeFixtureJSON(t, config, map[string]any{"microvm": map[string]any{"kernel": map[string]string{"path": candidate}, "image": strings.TrimPrefix(registry.URL, "http://") + "/fixture:v1"}})
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		cmd := exec.CommandContext(ctx, binary, "--config", config, "serve", "--listen", "127.0.0.1:0")
		output, err := cmd.CombinedOutput()
		cancel()
		log := string(output)
		if err == nil || strings.Contains(log, "listening for SSH connections") {
			t.Fatalf("unexpected listener startup: %v", err)
		}
		if candidate == partial {
			if !strings.Contains(log, "microvm.kernel.path") || !strings.Contains(log, want) || requests.Load() != 0 {
				t.Fatalf("truncated kernel: requests=%d, %s", requests.Load(), log)
			}
		} else if requests.Load() == 0 {
			t.Fatalf("compatible kernel did not reach fixture registry: %s", log)
		}
	}
}

func TestPVHBackendEntryAndNoteSelection(t *testing.T) {
	// The extra note points at an unrelated, empty note header in the zero-filled segment.
	const payload = 64 + 3*56 + 20
	note := elf.Prog64{Type: uint32(elf.PT_NOTE), Off: payload, Filesz: 12, Align: 4}
	for _, tc := range []struct {
		name          string
		entry         uint64
		before, valid bool
	}{
		{"at floor, final PVH note", 1 << 20, true, true},
		{"entry below high memory", 1<<20 - 1, true, false},
		{"trailing unrelated note", 1 << 20, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := loadFixture(t, note, tc.before, false)
			binary.LittleEndian.PutUint64(data[24:32], tc.entry)
			err := validatePVH(bytes.NewReader(data), int64(len(data)))
			if (err == nil) != tc.valid {
				t.Fatalf("unexpected preflight result %v", err)
			}
		})
	}
}
