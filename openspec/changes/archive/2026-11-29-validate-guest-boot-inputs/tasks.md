## 1. Validate the selected kernel

- [x] 1.1 Add portable tests for a valid stripped PVH ELF, an ordinary application, unrelated notes, truncation and an invalid entry address. Retain the ARM64 Image cases.
- [x] 1.2 Implement bounded PVH parsing in kernel preflight and verify the CLI fails before registry access or listener startup. Boot a supported PVH kernel on native x86-64 KVM.

## 2. Size and mount RAM roots from the final archive

- [x] 2.1 Build an inventory for distinct inodes, directory entries, link metadata, per-file data pages and bootstrap reserves. Test aliases, small files, arithmetic limits and supported kernel page sizes.
- [x] 2.2 Resolve automatic and explicit RAM from that inventory and available host resources. Verify diagnostic values for insufficient allocations and identical cold-cache and warm-cache decisions.
- [x] 2.3 Carry finite mount capacities through the worker into guest startup. Verify explicit extra guest memory still provides writable headroom and disk-backed settings retain their behavior.
- [x] 2.4 Run packaged guests with the 65,000-empty-file fixture and a page-heavy fixture. Record allocation, actual tmpfs blocks/inodes, successful provisioning and a writable home. Document RAM sizing and PVH errors.

Native Linux x86-64 and Apple silicon both extracted 65,000 empty files with 512 MiB of guest RAM. The 256 MiB mount reported 65,536 blocks of 4 KiB and 73,715 inode slots. With 65,536 one-byte files the automatic allocation was 701 MiB. Its 350 MiB mount reported 89,600 blocks and 89,728 inode slots. Both guests provisioned the account and wrote to its home. An explicit 768 MiB allocation produced a 384 MiB mount. Cold and warm starts both rejected 512 MiB for the one-byte fixture.

The native Linux run booted a kernel with a Xen entry in the file-backed init segment and rejected the packaged service's ordinary ELF before image lookup.
