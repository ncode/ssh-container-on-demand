## 1. Implementation and acceptance

- [x] 1.1 Exercise empty targets through cold and cached admission for RAM and ext4. Keep relative and absolute nonempty target controls.
- [x] 1.2 Cover forward chains, fan-out, missing targets and cycles. Confirm inode equality and a linear bound on guest link attempts.

## Verification

The previous extractor made 8,515 attempts for a 130-link fixture. The regression now bounds each dependency to two attempts and checks every resulting inode, missing targets and cycles. Linux and macOS passed the guest extraction and final path tests. A previously accepted empty target now fails cold export and both warm planners.
