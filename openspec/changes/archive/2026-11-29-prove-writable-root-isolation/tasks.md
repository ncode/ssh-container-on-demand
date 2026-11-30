## 1. Exercise the canonical scenario

- [x] 1.1 Extend the packaged suite to start two concurrent authenticated clients using the same service and account. Run the scenario separately in ext4 and RAM modes.
- [x] 1.2 Write a unique marker through one channel on A and compare exact contents from another channel on A. On B, verify the home is accessible and the marker is absent before writing a different value at the same relative path.

## 2. Prove isolation through teardown

- [x] 2.1 Read both values through fresh channels before closing A. Confirm B retains its own value after A closes, then check normal teardown. Ensure failed commands cannot satisfy absence assertions.
- [x] 2.2 Run the ordinary packaged VM test target on Linux KVM and Apple silicon macOS. Record both storage-mode results and the assertions that distinguish same-transport sharing from independent roots.

## Verification

The ordinary packaged VM target passed on Linux ARM64 KVM and Apple silicon macOS. In both ext4 and RAM modes, two authenticated clients used the same UID and home. Fresh channels compared exact values, verified absence in a writable directory, and read the second client's value after closing the first. Both workers removed their state on disconnect.
