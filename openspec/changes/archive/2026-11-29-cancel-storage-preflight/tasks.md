## 1. Implementation and acceptance

- [x] 1.1 Exercise a named pipe without a writer, a normal key and an oversized key. Report the configuration setting and terminate promptly.
- [x] 1.2 Check cancellation in archive scanning, planning, ext4 formatting and listener publication. Verify no readiness message and no retained probe on canceled startup.

## Verification

A test-owned public-key FIFO blocked the previous startup path. Regular keys and symlinks now pass, while FIFOs and oversized files receive configuration diagnostics. Tests canceled after an archive read and after actual ext4 block allocation. Packaged startup observed SIGTERM and exited without a listener announcement on Apple Virtualization and Linux KVM. Go vet and full race suites passed on both host platforms.
