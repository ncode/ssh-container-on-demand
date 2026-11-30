# SSH Container on Demand

Get a fresh Linux shell over SSH. Each admitted TCP connection boots a disposable microVM from an OCI image. Apple silicon Macs use Virtualization.framework. Linux hosts use Cloud Hypervisor with KVM. Disconnecting discards the guest and its writes. The guest includes its own SSH server.

## Quick start on macOS

You'll need an Apple silicon Mac running macOS 13 or later, Go 1.26.0 or later, and Xcode or the Command Line Tools. The first build may download Go modules.

```sh
make
cp config.example.yaml config.yaml
```

`make` builds and embeds the Linux guest bootstrap, then signs the macOS binary with the virtualization entitlement. Edit [the example config](config.example.yaml) you copied to `config.yaml`:

- `microvm.image`: a Linux ARM64 OCI image with `/bin/sh`. The example uses Alpine. The image supplies the filesystem, not the Linux kernel; its entrypoint and command are not run.
- `microvm.ssh_public_key`: the path to one OpenSSH public key file. If you need a key, run `ssh-keygen -t ed25519`.
- `microvm.kernel.path`: the path to an uncompressed ARM64 Linux `Image`. The kernel needs built-in initramfs, virtio PCI, block, console and vsock, devtmpfs, tmpfs, procfs, sysfs and Unix PTY support. The unprivileged shell readiness check uses Linux PID namespaces. Foreground job cleanup uses guest kernel support for pidfds (Linux 5.3 or later). The default disk-backed root also needs built-in ext4.

The [Firecracker CI kernel](https://s3.amazonaws.com/spec.ccfc.min/firecracker-ci/20261125-454a9e84e707-0/aarch64/vmlinux-6.18.62) was tested on Apple silicon. It's a demonstration artifact, not a production kernel or an automatic download.

Start the service:

```sh
./ssh-container-on-demand --config config.yaml serve
```

In another terminal, connect with the matching private key. Verify the SSH host key against the fingerprint printed by `serve` before trusting it.

```sh
ssh -i "$HOME/.ssh/id_ed25519" -p 2222 shell@127.0.0.1
```

## How it works

```mermaid
sequenceDiagram
    participant C as SSH client
    participant R as OCI registry
    box Host
        participant S as serve
        participant A as Local cache
        participant W as VM worker
    end
    participant G as Linux guest

    Note over S,W: 1. Server startup
    S->>R: Resolve image for host architecture
    alt Cache miss
        S->>R: Fetch OCI layers
        S->>A: Cache rootfs by digest
    end
    S->>A: Load or create SSH host key
    S->>S: Prepare initramfs<br/>Listen for TCP

    Note over C,G: 2. Each admitted connection
    C->>S: Open TCP connection
    S->>W: Start worker with lifetime and startup pipes
    W->>S: Report worker-owned state directory
    Note over W,G: Attach read-only rootfs archive<br/>and a private disk by default
    W->>G: Boot kernel and Go init<br/>using the host hypervisor
    G->>G: Set hostname<br/>Unpack image and provision account
    S->>W: Wait on Unix socket
    W->>G: Connect to SSH on vsock port 22
    Note over C,G: Relay SSH end to end over TCP, Unix socket and vsock
    G->>G: Authenticate and start<br/>a non-root shell

    Note over C,G: 3. Teardown
    C-->>S: Disconnect
    S->>W: Cancel and reap worker
    W->>W: Delete VM state and disk
```

- **Shared across guests:** `serve` resolves the image at startup and reuses a flattened archive by digest. The archive (limited to 1 GiB) and the stable SSH host key are stored in the user's cache directory. Each server keeps the validated kernel open until shutdown. Replace the configured path atomically and restart the service to select a new kernel. Each server prepares its initramfs in an unlinked file and passes a read-only descriptor to its workers. The operating system releases it when its last user exits. Older releases could leave named `sshvm-initramfs-*.cpio` files in the temporary directory. Remove an old file individually after confirming the server that created it and its workers have stopped. Keep the cached host key for subsequent logins.
- **Host-key recovery:** The cache keeps a private `ssh_host_ed25519_key` and a stable `.host-key.lock`. A fully prepared read-only cache can reuse its canonical key when the pending name is absent, with or without an existing lock. On restart, a valid unpublished `.ssh_host_ed25519_key.pending` is promoted if the canonical key is absent. A partial candidate is regenerated. Stop all publishers before rotating the canonical key. When upgrading, inspect legacy `.host-key-*` entries individually after all old publishers have stopped. Verify the owner, permissions and inode against the canonical file before removing a confirmed leftover. Preserve the canonical key and lock file.
- **Private to each VM:** The guest unpacks the archive into a writable root filesystem and restores file ownership and ordinary permissions from the image before login. Regular files and image directories retain their modification times, except where guest setup changes them. System files owned by root stay root-owned, and the login user can write to their home directory. There is no guest NIC or host directory mount. The chroot includes read-only `/proc` and `/sys`, hides other users' processes with `hidepid=2`, and makes SSH terminals available under `/dev/pts`.
- **Deleted on disconnect, shutdown, or loss of the serving process:** The worker and its VM are torn down, and the private disk file is removed. The host cache remains. SSH multiplexing reuses one TCP connection, so multiplexed sessions share one VM.

## Configuration

Set these optional values under `microvm:` in your config file:

| Setting | Default | What it controls |
| --- | --- | --- |
| `username` | `shell` | SSH login name and writable home directory (`/home/<username>`). |
| `uid` | `1000` | Non-root UID and primary GID. The guest provisions matching `/etc/passwd` and `/etc/group` entries. |
| `cpus` | `1` | vCPUs per VM. |
| `memory_mib` | `512` | RAM in MiB, assigned at boot. Use `0` for automatic sizing. RAM roots reserve space for page-rounded file contents, inode and directory metadata, guest startup and writable space. The tmpfs block limit uses half the assigned RAM. ARM64 Images with unspecified page size use a conservative 64 KiB estimate. |
| `disk_size_mib` | `1024` | Capacity in MiB of the private sparse ext4 disk. Use `0` for a RAM-backed writable root instead. |

On Linux, startup compares the total configured guest memory (`memory_mib` times `--max-connections`) with physical RAM and the tightest visible cgroup v1 or v2 hard memory limit, rounded down to MiB. Workers check their own allocation against the current ceiling again before launch. Capacity errors identify the requested allocation, ceiling and limiting source. Namespace boundaries can hide outer limits. Budget extra memory for the backend and other processes.

The default login starts in `/home/shell`. If you set `username`, use that name in your SSH command. Each guest's hostname is picked from the [bundled Brazilian mythology list](internal/microvm/brazilian_mythology_names.txt), normalized for Linux and given a suffix to distinguish concurrent VMs, for example `pirarucu-2750431623`. This is the hostname you see inside the guest, not a new address to connect to.

Cold OCI preparation allows up to 200,000 index entries and 256 MiB of accounted metadata, including temporary layer overlap. Relative symlinks that traverse above the guest root produce an image preparation error. In a shared cache, simultaneous starts for the same digest share one export. Different digests can export concurrently. Writable cache preparation reclaims interrupted versioned exports, including exports of other digests. Older `.export-*` directories have no ownership lease. To reclaim one, stop all service processes that use that cache, verify the individual directory, its owner and its contents, and remove only that confirmed staging directory. The first start with this exporter rebuilds older cached archives by image digest.

A disk must be at least the flattened archive size plus 128 MiB and no larger than 64 GiB. The service also checks that ext4 can supply the file slots and blocks the image needs. Increase `disk_size_mib` if startup reports insufficient capacity. Automatic memory sizing happens only before boot. With a RAM-backed root, it increases the allocation for larger images.

`serve` listens on `127.0.0.1:2222` by default. Set `--listen` to change it, `--max-connections` to change the maximum number of concurrent guests (default `2`), or `--boot-timeout` to change how long it waits for guest SSH (default `30s`). Excess TCP connections are closed. After the guest SSH server accepts a connection, the client has 30 seconds to authenticate. Authenticated connections can remain idle. Because a VM boots before the client's SSH key is checked, don't expose the listener directly to untrusted clients.

## Quick start on Linux

Use an x86-64 or ARM64 Linux host with Go 1.26.0 or later, an accessible `/dev/kvm`, and the `cloud-hypervisor` executable on `PATH`. [Cloud Hypervisor installation and kernel guide](https://www.cloudhypervisor.org/docs/prologue/quick-start/).

```sh
make
cp config.example.yaml config.yaml
```

Set `microvm.ssh_public_key` to your public key, `microvm.image` to an OCI image matching the host architecture, and `microvm.kernel.path` to a compatible guest kernel. On x86-64, preflight checks the physical entry in the Xen PVH note before downloading the image. Use a PVH-capable ELF kernel on x86-64 or an uncompressed Linux `Image` on ARM64. Enable the built-in Linux drivers described in the macOS setup, including the virtio console and vsock.

```sh
./ssh-container-on-demand --config config.yaml serve
```

Connect with the SSH command from the macOS quick start.

The Linux backend attaches the cached OCI archive read-only, creates private ext4 storage when configured, and relays SSH via Cloud Hypervisor's Unix socket. The guest has no NIC or host filesystem share. [Cloud Hypervisor vsock protocol](https://raw.githubusercontent.com/cloud-hypervisor/cloud-hypervisor/main/docs/vsock.md).

## Upgrades and rollbacks

The daemon launches a worker from its installed executable for each connection. The worker arguments and inherited file descriptors can change between releases. Use this order for both an upgrade and a rollback.

1. Build or stage the target release at a separate path. Keep the current executable available for rollback.
2. Drain active SSH connections, then stop every service using the executable. Wait for graceful shutdown to finish reaping workers. Stopping a service ends its remaining disposable sessions.
3. Replace the installed executable and restart the service with the same configuration, service account and host-key cache.
4. Connect using the previously trusted host key and run a command such as `id -u`. Successful authentication and the configured UID verify that the restarted daemon can launch its worker.

## Development with OpenSpec

The [current specifications](openspec/specs/) describe shipped behavior. Active changes include a rationale, design, acceptance scenarios, and implementation checklist. The [archive](openspec/changes/archive/) preserves completed changes. From the repository root, run `openspec list` to see pending work, `openspec show <change-name>` to read a proposal, and `openspec validate --all --strict` to check the specifications.

Concurrent release builds can share a checkout when each invocation selects its own output, for example `make build GOOS=linux GOARCH=amd64 BINARY=service-amd64` and `make build GOOS=linux GOARCH=arm64 BINARY=service-arm64`. Each invocation embeds a private guest input. Run `make test-packages` with Python 3 to verify the actual bytes of overlapping Linux packages. The standalone `make guest-bootstrap` target still writes the guest program to `internal/microvm/assets/guest-bootstrap`.

Run the real-VM smoke test with Python 3 on Apple silicon or Linux KVM with a compatible guest kernel and an Alpine image for the host architecture. Use an image digest to repeat a run with exactly the same base filesystem. The test serves its fixture by digest from a temporary loopback registry and launches the built executable through `serve` with a private cache and fresh SSH keys. It checks ownership, nested terminals and process cleanup in both storage modes. An isolated build missing its embedded bootstrap must fail during startup.

```sh
make test-vm VM_KERNEL=/path/to/kernel VM_IMAGE=docker.io/library/alpine:3.22
```

The ordinary `go test ./...` and `go test -race ./...` suites use a worker substitute.

### Release verification

Before publishing a release, run `make release-check` for the candidate revision on both an Apple silicon Mac and a Linux KVM host. Set `VM_KERNEL` to a compatible local kernel, `VM_KERNEL_SHA256` to its expected checksum recorded with the fixture, and `VM_IMAGE` to a matching Alpine image reference pinned by digest. The target copies the kernel into a private temporary directory, verifies that copy against the supplied digest, builds the release executable for the native host, and boots the verified copy in both storage modes. The target requires explicit passes for kernel preflight and both storage modes. A test filter that omits a required case fails verification. Require both native runs to pass before publishing.
