## 1. Exercise ELF file boundaries

- [x] 1.1 Extend ELF fixtures with a readable entry in a truncated load, a separate truncated load before and after the note, an extent one byte past EOF and overflowing offsets. Confirm preflight rejects each fixture.
- [x] 1.2 Add valid controls for an extent ending at EOF, a memory-only segment, stripped program headers and the writable init segment. Include invalid file size greater than memory size.

## 2. Enforce preflight in the service

- [x] 2.1 Pass the opened file’s size to the validator and check all file-backed load ranges before accepting any entry. Keep the existing PVH rules and verify the diagnostic includes the setting and cause.
- [x] 2.2 Exercise the service with a registry request counter and observable listener startup. Assert zero image requests and no listener for a truncated kernel, then boot a compatible x86-64 kernel on Linux KVM. Rerun ARM64 header checks.

## Verification

Five malformed ELF fixtures were accepted before the fix. The boundary tests now reject them and accept the valid controls. Full race and packaged guest suites passed on macOS and Linux ARM64, including the ARM64 kernel header checks. The packaged Linux x86-64 executable rejected a truncated load before listening or contacting the test registry and reached the registry with the compatible kernel under user-mode emulation. The same executable passed a digest check on native x86-64 Linux KVM, booted ext4 and RAM-backed guests, and passed SSH session, PTY status, disconnect and resize checks. The ordinary ELF negative control also passed.
