//go:build linux || (darwin && cgo)

package microvm

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/tarball"
	"golang.org/x/crypto/ssh"
)

func TestRealGuestSessions(t *testing.T) {
	binary, kernel, image := os.Getenv("SSHVM_TEST_BINARY"), os.Getenv("SSHVM_TEST_KERNEL"), os.Getenv("SSHVM_TEST_IMAGE")
	if binary == "" && kernel == "" && image == "" {
		t.Skip("run make test-vm with VM_KERNEL and VM_IMAGE")
	}
	if binary == "" || kernel == "" || image == "" {
		t.Fatal("make test-vm requires a built executable, VM_KERNEL and VM_IMAGE")
	}
	if err := CheckBackend(); err != nil {
		t.Fatal(err)
	}
	kernel, err := KernelPath(kernel)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(binary); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	scratch := t.TempDir()
	root := realGuestImage(t, ctx, image, scratch)
	host, err := stableHostKey(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	hostSigner, err := ssh.ParsePrivateKey(host)
	if err != nil {
		t.Fatal(err)
	}
	key, err := stableHostKey(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	userSigner, err := ssh.ParsePrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	bootstrap, err := initAssets.ReadFile("assets/guest-bootstrap")
	if err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	appendCPIO(&archive, "init", 0100755, bootstrap)
	appendCPIO(&archive, "authorized_key", 0100400, ssh.MarshalAuthorizedKey(userSigner.PublicKey()))
	appendCPIO(&archive, "host_key", 0100400, host)
	appendCPIO(&archive, "guest_account", 0100400, []byte(`{"username":"shell","uid":1000}`))
	appendCPIO(&archive, "TRAILER!!!", 0, nil)
	initrd := filepath.Join(scratch, "initramfs.cpio")
	if err := os.WriteFile(initrd, archive.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	sshConfig := &ssh.ClientConfig{
		User: "shell", Auth: []ssh.AuthMethod{ssh.PublicKeys(userSigner)},
		HostKeyCallback: ssh.FixedHostKey(hostSigner.PublicKey()),
	}
	for _, mode := range []struct {
		name string
		disk uint64
	}{{"ext4", 1024}, {"ram", 0}} {
		t.Run(mode.name, func(t *testing.T) {
			vm, err := NewServer(root, kernel, initrd, Resources{CPUs: 1, MemoryMiB: 512, DiskSizeMiB: mode.disk}, 1, 20*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			vm.executable = binary
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			serverCtx, stop := context.WithCancel(ctx)
			done := make(chan error, 1)
			var state string
			t.Cleanup(func() {
				stop()
				select {
				case err := <-done:
					if err != nil {
						t.Error(err)
					}
				case <-time.After(5 * time.Second):
					t.Error("guest teardown timed out")
				}
				if state != "" {
					if _, err := os.Stat(state); !os.IsNotExist(err) {
						t.Errorf("guest state survived teardown: %v", err)
					}
				}
			})
			go func() { done <- vm.Serve(serverCtx, listener) }()
			conn, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if err := conn.SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
				t.Fatal(err)
			}
			transport, channels, requests, err := ssh.NewClientConn(conn, listener.Addr().String(), sshConfig)
			if err != nil {
				t.Fatalf("SSH authentication: %v", err)
			}
			client := ssh.NewClient(transport, channels, requests)
			defer client.Close()
			hostName, err := realGuestCommand(client, "hostname")
			suffix := hostName[strings.LastIndex(hostName, "-")+1:]
			if _, parseErr := strconv.ParseUint(suffix, 10, 32); err != nil || parseErr != nil {
				t.Fatalf("look up guest state from hostname %q: %v", hostName, err)
			}
			state = filepath.Join("/tmp", stateDirPrefix+suffix)
			if _, err := os.Stat(state); err != nil {
				t.Fatalf("missing running worker state: %v", err)
			}
			checkRealGuest(t, client)
		})
	}
}

func realGuestImage(t *testing.T, ctx context.Context, reference, scratch string) string {
	t.Helper()
	ref, err := name.ParseReference(reference)
	if err != nil {
		t.Fatal(err)
	}
	image, err := remote.Image(ref, remote.WithContext(ctx), remote.WithPlatform(v1.Platform{OS: "linux", Architecture: runtime.GOARCH}))
	if err != nil {
		t.Fatalf("load VM_IMAGE: %v", err)
	}
	config, err := image.ConfigFile()
	if err != nil {
		t.Fatal(err)
	}
	if config.OS != "linux" || config.Architecture != runtime.GOARCH {
		t.Fatalf("VM_IMAGE is %s/%s, expected linux/%s", config.OS, config.Architecture, runtime.GOARCH)
	}
	probe := filepath.Join(scratch, "pty-probe")
	build := exec.CommandContext(ctx, "go", "build", "-trimpath", "-ldflags=-s -w", "-o", probe, "./testdata/ptyprobe")
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+runtime.GOARCH, "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build nested PTY probe: %v\n%s", err, output)
	}
	program, err := os.ReadFile(probe)
	if err != nil {
		t.Fatal(err)
	}
	var fixture bytes.Buffer
	writer := tar.NewWriter(&fixture)
	for _, entry := range []struct {
		header tar.Header
		data   []byte
	}{
		{tar.Header{Name: "tmp", Typeflag: tar.TypeDir, Mode: 01777}, nil},
		{tar.Header{Name: "bin/sshvm-pty-probe", Mode: 0755}, program},
		{tar.Header{Name: "var/sshvm-owner", Mode: 0640, Uid: 123, Gid: 456}, []byte("owned\n")},
	} {
		entry.header.Size = int64(len(entry.data))
		if err := writer.WriteHeader(&entry.header); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write(entry.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	layer, err := tarball.LayerFromReader(&fixture)
	if err != nil {
		t.Fatal(err)
	}
	image, err = mutate.AppendLayers(image, layer)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(scratch, "rootfs.tar")
	if err := exportRootFS(image, root); err != nil {
		t.Fatal(err)
	}
	return root
}

func realGuestCommand(client *ssh.Client, command string) (string, error) {
	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()
	output, err := session.CombinedOutput(command)
	return strings.TrimSpace(string(output)), err
}

func checkRealGuest(t *testing.T, client *ssh.Client) {
	t.Helper()
	output, err := realGuestCommand(client, "set -e; id -u; id -g; pwd; touch smoke; test ! -w /bin/sshvm-pty-probe; stat -c '%u:%g %a' /bin/sshvm-pty-probe /tmp /var/sshvm-owner")
	if err != nil || output != "1000\n1000\n/home/shell\n0:0 755\n0:0 1777\n123:456 640" {
		t.Fatalf("guest identity and filesystem metadata = %q, %v", output, err)
	}
	terminal, err := client.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	defer terminal.Close()
	if err := terminal.RequestPty("xterm", 24, 80, nil); err != nil {
		t.Fatal(err)
	}
	out, err := terminal.CombinedOutput("/bin/sshvm-pty-probe")
	if err != nil || strings.TrimSpace(string(out)) != "nested PTY passed" {
		t.Fatalf("nested terminal I/O: %q, %v", out, err)
	}
	foreground, err := client.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	defer foreground.Close()
	stdout, err := foreground.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := foreground.Start("echo $$; exec sleep 15"); err != nil {
		t.Fatal(err)
	}
	var pid int
	if _, err := fmt.Fscanln(stdout, &pid); err != nil || pid < 2 {
		t.Fatalf("read foreground process identity: %d, %v", pid, err)
	}
	if err := foreground.Close(); err != nil {
		t.Fatal(err)
	}
	orphan, err := realGuestCommand(client, "sleep 0.15 </dev/null >/dev/null 2>&1 & echo $!")
	orphanID, parseErr := strconv.Atoi(orphan)
	if err != nil || parseErr != nil || orphanID < 2 {
		t.Fatalf("launch adopted child: %q, %v", orphan, err)
	}
	wait := fmt.Sprintf("for i in 1 2 3 4 5 6 7 8 9 10; do test ! -e /proc/%d && test ! -e /proc/%d && { echo clean; exit 23; }; sleep 0.1; done; exit 1", pid, orphanID)
	result, err := realGuestCommand(client, wait)
	var exit *ssh.ExitError
	if !errors.As(err, &exit) || exit.ExitStatus() != 23 || result != "clean" {
		t.Fatalf("foreground and adopted process cleanup from a sibling channel: %q, %v", result, err)
	}
}
