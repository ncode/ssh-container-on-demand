/*
Copyright © 2020 Juliano Martinez <juliano@martinez.io>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ncode/ssh-container-on-demand/internal/guestconfig"
	"golang.org/x/sys/unix"
)

const guestRoot = "/rootfs"

func main() {
	if len(os.Args) == 3 && os.Args[1] == "unpack" {
		if err := unpackRootFS(os.Stdin, os.Args[2]); err != nil {
			log.Fatalf("unpack OCI rootfs: %q", err.Error())
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "ssh" {
		account, err := readGuestAccount()
		if err != nil {
			log.Fatalf("read guest account: %q", err.Error())
		}
		if err := serveSSH(account); err != nil {
			log.Fatalf("serve SSH: %q", err.Error())
		}
		return
	}
	if len(os.Args) != 1 {
		log.Fatal("invalid guest bootstrap arguments")
	}
	if os.Getpid() != 1 {
		log.Fatal("guest bootstrap must run as init")
	}
	if err := bootGuest(); err != nil {
		log.Printf("guest boot failed: %q", err.Error())
	}
	if err := unix.Reboot(unix.LINUX_REBOOT_CMD_POWER_OFF); err != nil {
		log.Printf("power off guest: %v", err)
	}
	for {
		time.Sleep(time.Hour)
	}
}

func bootGuest() error {
	serial, err := guestConsole()
	if err != nil {
		return fmt.Errorf("prepare guest console: %w", err)
	}
	log.SetOutput(serial)
	account, err := readGuestAccount()
	if err != nil {
		return fmt.Errorf("read guest account: %w", err)
	}
	if err := prepareGuest(account, serial); err != nil {
		return fmt.Errorf("prepare guest: %w", err)
	}
	if err := superviseSSH(); err != nil {
		return fmt.Errorf("serve SSH: %w", err)
	}
	return nil
}

func superviseSSH() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "ssh")
	cmd.Stdout, cmd.Stderr = log.Writer(), log.Writer()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start SSH service: %w", err)
	}
	defer cmd.Process.Release()
	// PID 1 owns its SSH child and adopted orphans. SSH owns its command waits.
	for {
		var status unix.WaitStatus
		pid, err := unix.Wait4(-1, &status, 0, nil)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return err
		}
		if pid == cmd.Process.Pid {
			return fmt.Errorf("SSH service exited with wait status %#x", int(status))
		}
	}
}

func readGuestAccount() (guestconfig.Account, error) {
	var account guestconfig.Account
	data, err := os.ReadFile("/guest_account")
	if err != nil {
		return account, err
	}
	if err := json.Unmarshal(data, &account); err != nil {
		return account, err
	}
	return account, account.Validate()
}

func guestConsole() (*os.File, error) {
	if err := os.MkdirAll("/dev", 0755); err != nil {
		return nil, err
	}
	if err := unix.Mount("devtmpfs", "/dev", "devtmpfs", 0, ""); err != nil {
		return nil, err
	}
	return os.OpenFile("/dev/hvc0", os.O_WRONLY, 0)
}

func prepareGuest(account guestconfig.Account, serial *os.File) error {
	if err := os.MkdirAll("/dev/pts", 0755); err != nil {
		return err
	}
	ptsOptions := fmt.Sprintf("uid=%d,mode=0620,ptmxmode=0666", account.UID)
	if err := unix.Mount("devpts", "/dev/pts", "devpts", unix.MS_NOSUID|unix.MS_NOEXEC, ptsOptions); err != nil {
		return fmt.Errorf("mount devpts: %w", err)
	}
	if err := os.MkdirAll("/proc", 0755); err != nil {
		return err
	}
	if err := unix.Mount("proc", "/proc", "proc", 0, ""); err != nil {
		return err
	}
	cmdline, err := os.ReadFile("/proc/cmdline")
	if err != nil {
		return err
	}
	args := strings.Fields(string(cmdline))
	var hostname string
	for _, arg := range args {
		if value, ok := strings.CutPrefix(arg, "sshvm.hostname="); ok {
			hostname = value
			break
		}
	}
	if hostname == "" {
		return errors.New("missing guest hostname")
	}
	if err := unix.Sethostname([]byte(hostname)); err != nil {
		return fmt.Errorf("set guest hostname: %w", err)
	}
	if err := os.Mkdir(guestRoot, 0755); err != nil {
		return err
	}
	if err := mountGuestRoot(args); err != nil {
		return fmt.Errorf("mount writable guest root: %w", err)
	}
	if err := os.Chown(guestRoot, int(account.UID), int(account.UID)); err != nil {
		return err
	}
	src, err := openGuestDisk("/dev/vda")
	if err != nil {
		return err
	}
	defer src.Close()
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "unpack", guestRoot)
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(account.UID), Gid: uint32(account.UID)}}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = src, serial, serial
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("unpack OCI root filesystem: %w", err)
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("rewind OCI root filesystem: %w", err)
	}
	if err := finalizeRootFS(src, guestRoot); err != nil {
		return fmt.Errorf("restore OCI root filesystem metadata: %w", err)
	}
	if err := os.Chown(guestRoot, 0, 0); err != nil {
		return err
	}
	if err := os.Chmod(guestRoot, 0755); err != nil {
		return err
	}
	dev, err := guestMountpoint("dev")
	if err != nil {
		return err
	}
	if err := unix.Mount("tmpfs", dev, "tmpfs", unix.MS_NOSUID|unix.MS_NOEXEC, "size=1m,mode=0755"); err != nil {
		return err
	}
	// The SSH server and its chrooted sessions need to see the same PTYs.
	pts := filepath.Join(dev, "pts")
	if err := os.Mkdir(pts, 0755); err != nil {
		return err
	}
	if err := unix.Mount("/dev/pts", pts, "", unix.MS_BIND, ""); err != nil {
		return fmt.Errorf("expose guest /dev/pts: %w", err)
	}
	if err := os.Symlink("pts/ptmx", filepath.Join(dev, "ptmx")); err != nil {
		return fmt.Errorf("expose guest /dev/ptmx: %w", err)
	}
	for _, device := range []struct {
		name         string
		major, minor uint32
	}{
		{"null", 1, 3}, {"zero", 1, 5}, {"urandom", 1, 9}, {"random", 1, 8}, {"tty", 5, 0},
	} {
		path := filepath.Join(dev, device.name)
		if err := unix.Mknod(path, unix.S_IFCHR|0666, int(unix.Mkdev(device.major, device.minor))); err != nil {
			return err
		}
		if err := os.Chmod(path, 0666); err != nil {
			return err
		}
	}
	const flags = unix.MS_RDONLY | unix.MS_NOSUID | unix.MS_NODEV | unix.MS_NOEXEC
	for _, fs := range []struct{ name, kind, options string }{
		{"proc", "proc", "hidepid=2"},
		{"sys", "sysfs", ""},
	} {
		target, err := guestMountpoint(fs.name)
		if err != nil {
			return err
		}
		if err := unix.Mount(fs.kind, target, fs.kind, flags, fs.options); err != nil {
			return fmt.Errorf("mount guest /%s: %w", fs.name, err)
		}
	}
	if err := provisionGuestAccount(guestRoot, account); err != nil {
		return err
	}
	if err := verifyLoginShell(account); err != nil {
		return fmt.Errorf("OCI image has no usable /bin/sh for login account: %w", err)
	}
	return nil
}

func verifyLoginShell(account guestconfig.Account) error {
	const marker = "sshvm-ready"
	const status = 37
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	probe := guestShell(ctx, account, "-c", fmt.Sprintf("printf %s; exit %d", marker, status))
	// Ending the probe's PID namespace also reaps any descendants of the image shell.
	probe.SysProcAttr.Cloneflags = unix.CLONE_NEWPID
	stdout, err := probe.StdoutPipe()
	if err != nil {
		return err
	}
	if err := probe.Start(); err != nil {
		return err
	}
	output, readErr := io.ReadAll(io.LimitReader(stdout, int64(len(marker)+1)))
	stdout.Close()
	runErr := probe.Wait()
	if err := errors.Join(readErr, ctx.Err()); err != nil {
		return err
	}
	var exit *exec.ExitError
	if !errors.As(runErr, &exit) || exit.ExitCode() != status || string(output) != marker {
		return errors.Join(errors.New("shell probe returned unexpected output or status"), runErr)
	}
	return nil
}

func mountGuestRoot(args []string) error {
	flags := uintptr(unix.MS_NOSUID | unix.MS_NODEV)
	if slices.Contains(args, "sshvm.disk=ext4") {
		disk, err := openGuestDisk("/dev/vdb")
		if err != nil {
			return err
		}
		disk.Close()
		return unix.Mount("/dev/vdb", guestRoot, "ext4", flags, "")
	}
	value := func(key string) (uint64, error) {
		for _, arg := range args {
			if raw, ok := strings.CutPrefix(arg, key+"="); ok {
				n, err := strconv.ParseUint(raw, 10, 48)
				if err == nil && n > 0 {
					return n, nil
				}
				break
			}
		}
		return 0, fmt.Errorf("invalid %s", key)
	}
	size, err := value("sshvm.tmpfs_mib")
	if err != nil {
		return err
	}
	inodes, err := value("sshvm.tmpfs_inodes")
	if err != nil {
		return err
	}
	if size > 1<<40 || inodes > 1<<32-1 {
		return errors.New("invalid tmpfs capacity")
	}
	return unix.Mount("tmpfs", guestRoot, "tmpfs", flags, fmt.Sprintf("mode=0755,size=%dm,nr_inodes=%d", size, inodes))
}

func openGuestDisk(path string) (*os.File, error) {
	for range 50 {
		file, err := os.Open(path)
		if err == nil || !errors.Is(err, os.ErrNotExist) {
			return file, err
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, fmt.Errorf("waiting for guest disk %s: %w", path, os.ErrNotExist)
}

func guestMountpoint(name string) (string, error) {
	target := filepath.Join(guestRoot, name)
	if err := os.Mkdir(target, 0755); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	info, err := os.Lstat(target)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("guest mountpoint /%s must be a directory", name)
	}
	return target, nil
}
