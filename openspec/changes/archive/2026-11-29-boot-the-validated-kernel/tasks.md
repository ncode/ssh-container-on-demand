## 1. Strengthen ARM64 validation

- [x] 1.1 Replace the header-only positive fixture. Cover empty and short files, valid magic with zero payload, supported modern Images and a bootable legacy-header control.
- [x] 1.2 Require real payload after the header. Add a packaged preflight test with registry request count, diagnostic and listener observation. Retain x86 PVH and ARM64 page-size controls.

## 2. Bind workers to the validated artifact

- [x] 2.1 Keep the selected kernel alive from preflight through service shutdown. Derive RAM page size from that artifact and update the private worker invocation, descriptor numbering, error paths and test helpers.
- [x] 2.2 Pass the same kernel object to Linux and macOS native loaders. Exercise concurrent workers, atomic replacement and unlink after startup. Verify failure and cancellation release all handles or snapshots.
- [x] 2.3 Boot packaged guests on Linux x86-64 KVM, Linux ARM64 KVM and Apple silicon macOS. Replace the configured name with an incompatible artifact before admission, verify the running generation still boots, then verify a restarted service rejects the replacement.

## Verification

The packaged service authenticated two guests after atomic replacement and a third after unlink on Linux x86-64 KVM, Linux ARM64 KVM and Apple silicon. Restarts rejected the replacement and missing name. Header-only ARM64 input failed before registry access or listener startup. Linux ARM64 also booted a zero-image-size legacy-header fixture. Apple silicon accepted that fixture at preflight but its native loader rejected it with both the previous pathname-based executable and the descriptor-based executable. Worker exit and service shutdown release their inherited references.
