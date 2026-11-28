## 1. Exercise contention and cancellation

- [x] 1.1 Use a synchronized test holder for cold publication and pending-key recovery. Cancel a waiting startup while the holder remains live and check that no key entry or lock ownership changes.
- [x] 1.2 Cover cancellation just as the lock becomes available, normal concurrent publication and validated reuse on a read-only cache.

## 2. Propagate shutdown through identity setup

- [x] 2.1 Pass startup context to initramfs and key publication, and reuse cancellable exclusive locking. Keep pending recovery and atomic publication inside the locked section.
- [x] 2.2 Run the real serve command, signal termination while it waits, and require exit before the holder is released within a five-second test deadline. Start again after release and compare fingerprints. Exercise Linux and Darwin lock paths.

## Verification

The baseline service remained blocked five seconds after SIGTERM. On Linux and macOS the packaged tests observed the waiter’s open lock descriptor, sent SIGTERM and saw the cancellation diagnostic while the holder remained live. Cold publication and pending recovery preserved the cache, and a subsequent connection authenticated with the original pinned host key. Read-only reuse and concurrent publisher recovery also passed.
