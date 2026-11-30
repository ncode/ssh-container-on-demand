## 1. Exercise warm and recovery paths

- [x] 1.1 Create an unprivileged fixture with a private mode-0500 cache, a readable mode-0400 preprovisioned key, complete cached image and separate writable runtime area. Cover absence of a lock and an existing read-only lock.
- [x] 1.2 Add negative cases for invalid or insecure canonical entries, a pending symlink or hard link, unreadable pending metadata, a valid pending candidate and a missing canonical key. Assert failure preserves entries when recovery cannot write.

## 2. Implement and verify reuse

- [x] 2.1 Use the validated key directly only after confirming pending absence. Retain locked rereads, no-replace publication and concurrent winner handling on slow paths. Re-run cold publication, crash recovery and rotation tests under the race detector.
- [x] 2.2 Start the packaged service twice from the read-only warm cache and authenticate using an independently pinned fingerprint. Check names, metadata and lack of cache mutations. Run as an unprivileged user on supported platforms and exercise an actual read-only mount on Linux where available.

The original service failed the two unprivileged reuse cases while opening its lock. Both native packaged suites now authenticate against an independently generated public key with the lock absent and present. Cache names, inodes, sizes, modes and modification times were unchanged. Linux ran both service restarts as a non-root user with the cache bind-mounted read-only in the service mount namespace. Invalid entries and unobservable pending metadata produced errors, and a valid pending identity recovered after write access returned. Both host race suites and the final recovery tests passed.
