## 1. Validate the selected kernel

- [ ] 1.1 Add portable tests for a valid stripped PVH ELF, an ordinary application, unrelated notes, truncation and an invalid entry address. Retain the ARM64 Image cases.
- [ ] 1.2 Implement bounded PVH parsing in kernel preflight and verify the CLI fails before registry access or listener startup. Boot a supported PVH kernel on native x86-64 KVM.

## 2. Size and mount RAM roots from the final archive

- [ ] 2.1 Build an inventory for distinct inodes, directory entries, link metadata, per-file data pages and bootstrap reserves. Test aliases, small files, arithmetic limits and supported kernel page sizes.
- [ ] 2.2 Resolve automatic and explicit RAM from that inventory and available host resources. Verify diagnostic values for insufficient allocations and identical cold-cache and warm-cache decisions.
- [ ] 2.3 Carry finite mount capacities through the worker into guest startup. Verify explicit extra guest memory still provides writable headroom and disk-backed settings retain their behavior.
- [ ] 2.4 Run packaged guests with the 65,000-empty-file fixture and a page-heavy fixture. Record allocation, actual tmpfs blocks/inodes, successful provisioning and a writable home. Document RAM sizing and PVH errors.
