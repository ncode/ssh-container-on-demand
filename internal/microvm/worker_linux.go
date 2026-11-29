package microvm

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"

	"golang.org/x/sys/unix"
)

// CheckBackend checks that Cloud Hypervisor and KVM are available before image preparation.
func CheckBackend() error {
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return fmt.Errorf("serving on Linux requires amd64 or arm64, got %s", runtime.GOARCH)
	}
	if _, err := exec.LookPath("cloud-hypervisor"); err != nil {
		return fmt.Errorf("find cloud-hypervisor on PATH: %w", err)
	}
	return checkKVM("/dev/kvm")
}

func checkKVM(path string) error {
	kvm, err := os.OpenFile(path, os.O_RDWR|unix.O_NONBLOCK, 0)
	if err != nil {
		return fmt.Errorf("open KVM device: %w", err)
	}
	defer kvm.Close()
	// Stable constants from linux/kvm.h, KVM_GET_API_VERSION and KVM_API_VERSION.
	const getAPIVersion = 0xae00
	const supported = 12
	version, err := unix.IoctlRetInt(int(kvm.Fd()), getAPIVersion)
	if err != nil {
		return fmt.Errorf("query KVM API version: %w", err)
	}
	if version != supported {
		return fmt.Errorf("KVM API version %d, require %d", version, supported)
	}
	return nil
}

func hostResourceLimits() (minCPU, maxCPU, minMemory, maxMemory uint64, source string, err error) {
	var host unix.Sysinfo_t
	if err := unix.Sysinfo(&host); err != nil {
		return 0, 0, 0, 0, "", fmt.Errorf("read host memory capacity: %w", err)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	capacity, source, err := cgroupMemory(linuxCgroupFS{os.DirFS("/")}, uint64(host.Totalram)*uint64(host.Unit), unix.Gettid())
	if err != nil {
		return 0, 0, 0, 0, "", fmt.Errorf("discover Linux memory capacity: %w", err)
	}
	return 1, uint64(min(runtime.NumCPU(), 255)), 512, capacity / mib, source, nil
}

func dialGuestSSH(ctx context.Context, dialer *net.Dialer, socket string) (net.Conn, error) {
	return dialCloudVSock(ctx, dialer, socket)
}

func runWorkerVM(ctx context.Context, dir string, kernel, initrd, rootfs *os.File, resources Resources, hostname string) error {
	if !hostnamePattern.MatchString(hostname) {
		return errors.New("invalid guest hostname")
	}
	size, err := rootFSSize(rootfs)
	if err != nil {
		return err
	}
	resources, err = resources.resolve(size, 1)
	if err != nil {
		return err
	}
	disks := []string{"path=/proc/self/fd/3,readonly=on,image_type=raw"}
	cmdline := "console=hvc0 rdinit=/init panic=1 sshvm.hostname=" + hostname
	tmpfs, err := resources.tmpfsCommandLine()
	if err != nil {
		return err
	}
	cmdline += tmpfs
	if resources.DiskSizeMiB != 0 {
		privateDisk := filepath.Join(dir, "rootfs.ext4")
		if err := createRootDisk(ctx, privateDisk, int64(resources.DiskSizeMiB)*mib, resources.RootInodes); err != nil {
			return err
		}
		disks = append(disks, "path="+privateDisk+",image_type=raw")
		cmdline += " sshvm.disk=ext4"
	}
	args := []string{
		"--kernel", "/proc/self/fd/5", "--initramfs", "/proc/self/fd/4", "--cmdline", cmdline,
		"--cpus", fmt.Sprintf("boot=%d", resources.CPUs),
		"--memory", fmt.Sprintf("size=%dM", resources.MemoryMiB),
		"--console", "file=" + filepath.Join(dir, "serial.log"),
		"--serial", "off",
		"--vsock", "cid=3,socket=" + filepath.Join(dir, "ssh.sock"),
		"--disk",
	}
	cmd := exec.CommandContext(ctx, "cloud-hypervisor", append(args, disks...)...)
	cmd.ExtraFiles = []*os.File{rootfs, initrd, kernel}
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	// Linux ties the parent-death signal to the calling thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// Disk formatting may outlast a change to the worker's cgroup limit.
	if _, err := resources.resolve(size, 1); err != nil {
		return err
	}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("run Cloud Hypervisor: %w", err)
	}
	return nil
}
