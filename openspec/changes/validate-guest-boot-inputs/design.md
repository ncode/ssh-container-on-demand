## Context

KernelPath runs before registry access. On Linux x86-64 it accepts an ELF based on class and machine. The RAM branch of Resources.resolve estimates memory from tar bytes, and the guest mounts tmpfs with default block and inode limits.

## Goals / Non-Goals

Reject unusable boot inputs before serving and make accepted RAM configurations agree with the guest mount. Preserve ext4 resource validation, the 512 MiB floor and ARM64 Linux Image support.

## Decisions

1. For the x86-64 Linux backend inspect little-endian ELF program headers and bounded PT_NOTE contents for the Xen physical 32-bit entry (type 18). Parse aligned records within segment and file bounds and validate that the decoded entry refers to loadable kernel code. Accept stripped kernels with program headers. Return an actionable microvm.kernel.path error for a missing or malformed entry before contacting the registry. Test notes with unrelated neighbors. See the [PVH loader implementation](https://github.com/rust-vmm/linux-loader/blob/main/src/loader/elf/mod.rs).
2. Scan the final tar once during RAM-mode admission. Count distinct inodes, directory entries including implicit parents and hard-link names, and per-file page-rounded data. Budget directory/link metadata, boot-time mounts and account provisioning. Keep space for normal guest startup and the writable home. Use checked arithmetic. Reuse the ext4 inventory logic where its semantics match. Keep filesystem-specific overhead separate.
3. Account for the guest kernel page size, including supported ARM64 configurations. For kernels whose page size cannot be identified reliably, use a documented conservative bound for data/metadata estimates. Express mount size in bytes and inode capacity in counts. Compare required capacities with guest memory after boot reserves. Automatic mode chooses a sufficient allocation within host limits. A sufficient explicit value stays fixed, and insufficient values fail with the setting and limiting resource.
4. Pass the resolved plan to the worker and bootstrap, validate it at each handoff and apply finite tmpfs limits. Preserve useful writable capacity for small images and for operators who intentionally allocate more RAM. Verify df block and inode capacities, extraction and account creation in the live guest. Linux's default tmpfs capacity depends on RAM and page size. [Kernel tmpfs documentation](https://docs.kernel.org/filesystems/tmpfs.html)

## Risks / Trade-offs

Counting tar padding as data, counting aliases as new inodes or assuming the host page size can give incorrect admission. Compare unit estimates against measured guest usage for a dense inode fixture and a page-heavy fixture. Use the corrected archive from correct-oci-layer-index for the final integrated run.
