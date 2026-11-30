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
	t.Run("aggregate", func(t *testing.T) {
		limit(1024)
		for _, disk := range []uint64{0, 512} {
			if _, err := launchService(t, ctx, binary, kernel, image, home, disk, 768, 2); err == nil ||
				!strings.Contains(err.Error(), "--max-connections 2") || !strings.Contains(err.Error(), "1024 MiB (cgroup v2 memory.max)") {
				t.Errorf("disk %d accepted aggregate overcommit or gave the wrong diagnostic: %v", disk, err)
			}
			if _, err := launchService(t, ctx, binary, kernel, image, home, disk, 512, 2); err != nil {
				t.Errorf("disk %d rejected an exact fit: %v", disk, err)
			}
			noLaunch()
		}
	})
	t.Run("after-preparation", func(t *testing.T) {
		testPreparedMemoryAdmission(t, ctx, binary, kernel, image, home, group, marker)
	})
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

// The instrumented package adds a synchronous observation point after formatting.
// Production workers have no test flags or environment-controlled launch hooks.
func buildPreparedWorker(t *testing.T, ctx context.Context) string {
	t.Helper()
	dir := t.TempDir()
	src, err := os.ReadFile("worker_linux.go")
	if err != nil {
		t.Fatal(err)
	}
	const anchor = "cmd := exec.CommandContext(ctx, \"cloud-hypervisor\","
	if strings.Count(string(src), anchor) != 1 {
		t.Fatal("cannot locate backend command construction")
	}
	gate := `if err := exec.CommandContext(ctx, os.Getenv("SSHVM_PREPARED_GATE"), dir, fmt.Sprint(resources.MemoryMiB), fmt.Sprint(resources.DiskSizeMiB)).Run(); err != nil { return err }
	`
	worker := filepath.Join(dir, "worker_linux.go")
	if err := os.WriteFile(worker, []byte(strings.Replace(string(src), anchor, gate+anchor, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	build := func(name string, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = "../.."
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build instrumented package: %s, %v", out, err)
		}
	}
	bootstrap := filepath.Join(dir, "bootstrap")
	build("make", "guest-bootstrap", "GUEST_BINARY="+bootstrap)
	overlay := filepath.Join(dir, "overlay.json")
	writeFixtureJSON(t, overlay, map[string]any{"Replace": map[string]string{
		"internal/microvm/worker_linux.go": worker, "internal/microvm/assets/bootstrap": bootstrap,
	}})
	binary := filepath.Join(dir, "service")
	build("go", "build", "-overlay", overlay, "-o", binary, ".")
	return binary
}

func testPreparedMemoryAdmission(t *testing.T, ctx context.Context, launcher, kernel, image, home, group, launches string) {
	if os.Getenv("SSHVM_TEST_CGROUP_MOUNTS") == "1" {
		mode, err := exec.CommandContext(ctx, "findmnt", "-n", "-o", "PROPAGATION", "--target", group).Output()
		if err != nil || strings.TrimSpace(string(mode)) != "private" {
			t.Fatal("mount tests require a private mount namespace", err)
		}
	}
	t.Setenv("SSHVM_TEST_BINARY", buildPreparedWorker(t, ctx))
	dir := t.TempDir()
	gate := filepath.Join(dir, "prepared")
	mode := filepath.Join(dir, "mode")
	state := filepath.Join(dir, "state")
	t.Setenv("SSHVM_PREPARED_GATE", gate)
	t.Setenv("SSHVM_GATE_MODE", mode)
	t.Setenv("SSHVM_GATE_STATE", state)
	t.Setenv("SSHVM_GATE_LIMIT", filepath.Join(group, "memory.max"))
	script := `#!/bin/sh
set -eu
if [ "$3" != 0 ]; then
  test "$(blkid -p -o value -s TYPE "$1/rootfs.ext4")" = ext4
fi
printf '%s' "$1" > "$SSHVM_GATE_STATE"
case "$(cat "$SSHVM_GATE_MODE")" in
  lower) echo $((($2 - 1) * 1048576)) > "$SSHVM_GATE_LIMIT" ;;
  exact) echo $(($2 * 1048576)) > "$SSHVM_GATE_LIMIT" ;;
  cover) mount --bind "$SSHVM_GATE_MODE" "$SSHVM_GATE_LIMIT" ;;
esac
`
	if err := os.WriteFile(gate, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	for _, disk := range []uint64{512, 0} {
		t.Run(fmt.Sprintf("disk-%d", disk), func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(group, "memory.max"), []byte("max"), 0600); err != nil {
				t.Fatal(err)
			}
			mem := uint64(769)
			if disk == 0 {
				mem = 0
			}
			svc, err := launchService(t, ctx, launcher, kernel, image, home, disk, mem, 1)
			if err != nil {
				t.Fatal(err)
			}
			modes := []string{"lower"}
			if os.Getenv("SSHVM_TEST_CGROUP_MOUNTS") == "1" {
				modes = append(modes, "cover")
			}
			for _, action := range modes {
				if err := os.WriteFile(mode, []byte(action), 0600); err != nil {
					t.Fatal(err)
				}
				conn, err := net.DialTimeout("tcp", svc.address, time.Second)
				if err != nil {
					t.Fatal(err)
				}
				conn.SetReadDeadline(time.Now().Add(5 * time.Second))
				var buf [1]byte
				n, readErr := conn.Read(buf[:])
				conn.Close()
				if action == "cover" {
					if err := unix.Unmount(filepath.Join(group, "memory.max"), 0); err != nil {
						t.Fatal(err)
					}
				}
				if n != 0 || readErr == nil {
					t.Fatal("backend admitted a rejected allocation")
				}
				if _, err := os.Stat(launches); !os.IsNotExist(err) {
					t.Fatal("backend invoked after final ceiling change")
				}
				name, err := os.ReadFile(state)
				if err != nil || observedStatePath(string(name)) == "" {
					t.Fatal("worker never reached the prepared boundary", err)
				}
				if _, err := os.Stat(string(name)); !os.IsNotExist(err) {
					t.Fatal("private worker state survived rejection", err)
				}
				want := fmt.Sprintf("requires %d MiB, effective maximum %d MiB", max(mem, 512), max(mem, 512)-1)
				if action == "cover" {
					want = "covered by another mount"
				}
				logs, err := os.ReadFile(svc.logPath)
				if err != nil || !strings.Contains(string(logs), want) {
					t.Fatalf("missing late admission diagnostic %q: %s, %v", want, logs, err)
				}
				if err := os.WriteFile(filepath.Join(group, "memory.max"), []byte("max"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(mode, []byte("exact"), 0600); err != nil {
				t.Fatal(err)
			}
			svc.connect(t).Close()
			b, err := os.ReadFile(launches)
			if err != nil || string(b) != "launched\n" {
				t.Fatal("expected one exact-fit backend launch", err)
			}
			if err := os.Remove(launches); err != nil {
				t.Fatal(err)
			}
		})
	}
}
