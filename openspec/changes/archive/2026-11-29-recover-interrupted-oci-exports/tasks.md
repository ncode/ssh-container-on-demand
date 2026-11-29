## 1. Define staging ownership and crash boundaries

- [x] 1.1 Add a subprocess exporter with deterministic barriers at registration, mid-write, completed write and immediately after publication. Record whether canonical and staging references exist and how many staging bytes remain.
- [x] 1.2 Create same-digest and different-digest concurrent cases. Keep a publisher blocked in payload I/O and a reader holding a complete archive while a separate process attempts recovery.

## 2. Implement recoverable cold export

- [x] 2.1 Introduce versioned private staging and OS-released leases. Serialize only registration and removal decisions. Verify the stage and lease identities before removal and cover partial registration or interrupted cleanup.
- [x] 2.2 Retain bounded writes and atomic no-replace publication. Reuse an existing validated winner after a race. Preserve ordinary error, cancellation and read-only warm-hit behavior.

## 3. Verify recovery and upgrade behavior

- [x] 3.1 Kill the exporter at each barrier, trigger a later writable preparation of the same and a different digest, and assert abandoned staging bytes return to zero. Repeat recovery to check idempotence. Verify live publishers finish and held readers receive the original complete bytes.
- [x] 3.2 Test unexpected entries and older staging names. Document targeted offline legacy cleanup and record subprocess race results on Linux and macOS.

## Verification

Subprocess interruption on macOS and Linux covered empty registration, 8,192 bytes mid-write, the closed 34,304-byte tar, and its published hard link. Same- and different-digest preparations released abandoned stages, preserved a concurrent lease and returned the complete bytes to a held reader. The full race suite passed on both platforms. The packaged suites passed on Apple silicon and Linux KVM with RAM and ext4 guests. A contended warm-cache deadline regression failed before the fix and passed afterward. The locked-inode check preserved a replacement at acquisition, and the read-only fixture deferred cleanup until a writable preparation.
