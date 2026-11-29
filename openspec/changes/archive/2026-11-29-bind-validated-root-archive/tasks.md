## 1. Implementation and acceptance

- [x] 1.1 Change size checks, both planners, server lifetime and both worker backends to consume the same selected file. Update all private handoff callers.
- [x] 1.2 Exercise concurrent packaged admissions after replacement and unlink; verify the selected archive remains usable, and a fresh service validates its own selection.

## Verification

Packaged Apple Virtualization and Linux KVM services each admitted two concurrent authenticated clients after atomic archive replacement and unlink, with RAM and ext4 roots. A fresh service rejected the invalid replacement in both modes. The regression failed before descriptor handoff. The Go race suite and native package checks passed on macOS.
