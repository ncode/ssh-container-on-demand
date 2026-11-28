## Context

`prepareCachedRootFS` creates a new `.export-*` directory for each miss, writes a bounded tar, then publishes by hard link. Deferred directory removal covers ordinary errors. It cannot run when the process is killed.

## Goals / Non-Goals

Bound abandoned archive storage across restarts while retaining digest-based publication, atomic visibility, active readers, simultaneous exporters and usable read-only warm caches.

## Decisions

1. Introduce a private, versioned staging namespace for new publishers. Give each export an ownership lease released by the OS on process death. Protect registration, ownership acquisition and removal with a short-lived cache coordination lock so a scanner cannot remove a newly registered live export. Use the open cache directory as the stable coordination lock. Each private staging file uses a reserved versioned prefix, the destination digest and a random token. Append the inode number at registration before writing payload bytes so a replacement at the same name is distinguishable after a crash. The staging file itself holds the export lease. Release the coordination lock before payload I/O.

2. On writable preparation, inspect only protocol-owned entries. Reclaim abandoned stages, including interrupted registrations, only after proving exclusive ownership and matching the directory entry to the locked inode through the open cache directory. A stage with two names can be unlinked only when the other name is its canonical archive. Skip active leases without waiting for their exports to finish. Use close-on-exec descriptors. A process killed while cleaning up must leave recoverable state.

3. Finish and close the tar before no-replace publication. A same-digest loser adopts a validated, complete winner. Removing a stage after publication releases only the staging name. An open reader and the canonical archive keep their own references. Preserve concurrency for different digests.

4. Keep a complete cache hit usable on read-only media. Stage maintenance can be deferred to the next writable preparation. Keep the current canonical archive generation because output bytes and image semantics are unchanged.

## Risks / Trade-offs

Older `.export-*` directories lack a reliable liveness protocol. Leave them outside automated recovery. Document individual inspection and cleanup with older publishers stopped. Refuse unexpected links or types in the new namespace without following them. Validate simultaneous recovery and export on Linux and macOS.
