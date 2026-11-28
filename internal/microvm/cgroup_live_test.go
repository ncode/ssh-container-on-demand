//go:build linux

package microvm

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestDelegatedMemoryAdmission(t *testing.T) {
	parent := os.Getenv("SSHVM_TEST_CGROUP_PARENT")
	if parent == "" {
		t.Skip("requires a delegated cgroup v2 test parent and packaged VM inputs")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	group, err := os.MkdirTemp(parent, "sshvm-test-")
	if err != nil {
		t.Fatal(err)
	}
	remove := func(dir string) {
		t.Cleanup(func() {
			if err := os.Remove(dir); err != nil {
				t.Error(err)
			}
		})
	}
	remove(group)
	write := func(path, value string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(group, "cgroup.subtree_control"), "+memory")
	leaf := filepath.Join(group, "leaf ")
	if err := os.Mkdir(leaf, 0700); err != nil {
		t.Fatal(err)
	}
	remove(leaf)
	limit := func(m uint64) { write(filepath.Join(group, "memory.max"), fmt.Sprint(m*mib)) }
	dir := t.TempDir()
	script := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\nset -eu\n"+body+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		return p
	}
	binary := script("service", `echo $$ > "$SSHVM_LEAF/cgroup.procs"
exec "$SSHVM_TEST_BINARY" "$@"`)
	backend, err := exec.LookPath("cloud-hypervisor")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSHVM_BACKEND", backend)
	marker := filepath.Join(dir, "launches")
	t.Setenv("SSHVM_MARKER", marker)
	script("cloud-hypervisor", `echo launched >> "$SSHVM_MARKER"
exec "$SSHVM_BACKEND" "$@"`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("SSHVM_LEAF", leaf)
	kernel := os.Getenv("SSHVM_TEST_KERNEL")
	image := realGuestImage(t, ctx, os.Getenv("SSHVM_TEST_IMAGE"), t.TempDir())
	home := t.TempDir()
	noLaunch := func() {
		t.Helper()
		if _, err := os.Stat(marker); !os.IsNotExist(err) {
			t.Fatalf("unexpected backend invocation: %v", err)
		}
	}
	limit(448)
	for _, disk := range []uint64{0, 512} {
		for _, mem := range []uint64{0, 768} {
			_, err := launchService(t, ctx, binary, kernel, image, home, disk, mem, 1)
			if err == nil || !strings.Contains(err.Error(), "448 MiB (cgroup v2 memory.max)") || !strings.Contains(err.Error(), fmt.Sprintf("requires %d MiB", max(512, mem))) {
				t.Fatalf("disk %d memory %d: %v", disk, mem, err)
			}
			noLaunch()
		}
	}
	limit(769)
	svc, err := launchService(t, ctx, binary, kernel, image, home, 512, 769, 1)
	if err != nil {
		t.Fatal(err)
	}
	limit(768)
	conn, err := net.DialTimeout("tcp", svc.address, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var buf [1]byte
	if n, err := conn.Read(buf[:]); n != 0 || err == nil {
		t.Fatal("over-limit worker accepted connection")
	}
	logs, err := os.ReadFile(svc.logPath)
	if err != nil || !strings.Contains(string(logs), "requires 769 MiB, effective maximum 768 MiB") {
		t.Fatalf("worker revalidation diagnostic missing: %v", err)
	}
	noLaunch()
	if os.Getenv("SSHVM_TEST_CGROUP_MOUNTS") == "1" {
		t.Run("mount-identity", func(t *testing.T) {
			// The caller runs the test under unshare --mount --propagation private.
			mode, err := exec.Command("findmnt", "-n", "-o", "PROPAGATION", "--target", group).Output()
			if err != nil || strings.TrimSpace(string(mode)) != "private" {
				t.Fatal("mount tests require a private mount namespace", err)
			}
			alias := t.TempDir()
			mount := func(from, to string) func() {
				t.Helper()
				if err := unix.Mount(from, to, "", unix.MS_BIND, ""); err != nil {
					t.Fatal(err)
				}
				mounted := true
				detach := func() {
					if mounted {
						if err := unix.Unmount(to, 0); err != nil {
							t.Fatal(err)
						}
						mounted = false
					}
				}
				t.Cleanup(detach)
				return detach
			}
			detachAlias := mount(group, alias)
			// An empty regular file cannot supply a memory-controller value.
			empty := filepath.Join(t.TempDir(), "empty")
			write(empty, "")
			uncover := mount(empty, filepath.Join(group, "memory.max"))
			if _, err := launchService(t, ctx, binary, kernel, image, home, 512, 769, 1); err == nil || !strings.Contains(err.Error(), "effective maximum 768 MiB") {
				t.Fatalf("above verified ceiling: %v", err)
			}
			exact, err := launchService(t, ctx, binary, kernel, image, home, 512, 768, 1)
			if err != nil {
				t.Fatalf("exact fit through alias: %v", err)
			}
			detachAlias()
			if _, err := launchService(t, ctx, binary, kernel, image, home, 512, 768, 1); err == nil || !strings.Contains(err.Error(), "covered by another mount") {
				t.Fatalf("startup with obscured ceiling: %v", err)
			}
			conn, err := net.DialTimeout("tcp", exact.address, time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			if n, err := conn.Read(buf[:]); n != 0 || err == nil {
				t.Fatal("worker accepted a guest with an unverified limit")
			}
			logs, err := os.ReadFile(exact.logPath)
			if err != nil || !strings.Contains(string(logs), "covered by another mount") {
				t.Fatalf("worker discovery diagnostic: %s, %v", logs, err)
			}
			noLaunch()
			uncover()
			exact.connect(t)
		})
	}
	limit(1536)
	svc.connect(t)
	if _, err := os.Stat(marker); err != nil {
		t.Fatal(err)
	}
}
