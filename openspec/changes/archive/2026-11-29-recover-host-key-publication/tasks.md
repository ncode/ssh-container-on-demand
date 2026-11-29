## 1. Implement single-name publication and recovery

- [x] 1.1 Build a cold-cache subprocess fixture with synchronization before write completion, just before publication and immediately after publication. Capture only file type, permissions, name count and public fingerprint.
- [x] 1.2 Under a stable per-cache lock, validate the canonical identity, handle the reserved pending path, create a private candidate and atomically publish it without replacement on Linux and Darwin. Check write, close and publication failures and handle a concurrent winner.
- [x] 1.3 Test recovery of partial and valid pending candidates after process death. Assert the pending name is already absent after successful publication even if the publisher is killed before normal cleanup. Verify permissions, invalid canonical files and unexpected staging entries.

## 2. Verify compatibility with existing identities

- [x] 2.1 Race cold initializers, terminate one at a known boundary, and authenticate against the surviving identity after restart. Include a packaged first start with an empty identity cache, using an independently captured public fingerprint for subsequent pinning.
- [x] 2.2 Verify that a pre-existing canonical key is preserved, operator rotation takes effect and unrelated files survive recovery. Exercise both supported OS publication implementations and run the race suite.
- [x] 2.3 Document recovery of unpublished candidates, the private mode and the procedure for individually identified legacy leftovers after stopping older publishers. Keep private bytes and raw operational logs out of test evidence.

Verified deterministic process death with a partial candidate, a complete candidate, and immediately after publication. Concurrent initializers agreed on the public fingerprint. Both native race suites and packaged SSH suites passed with empty initial identity caches and pinned restarts. Additional cases cover invalid canonical files, unexpected links, rotation, write and close failures, and a concurrent winner.
