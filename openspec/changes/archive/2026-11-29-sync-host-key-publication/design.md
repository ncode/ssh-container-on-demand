## Context

A rename publishes a complete key to other processes before the filesystem has to persist its contents or directory entry. A host restart can lose an identity already presented to clients.

## Goals

Before returning a newly published identity, the service SHALL flush the candidate and the directory entry using the platform filesystem synchronization operations. Concurrent starts and retries SHALL honor the publication boundary.

## Decisions

Preserve the existing no-replace rename and identity checks. A sync failure must surface as a startup error. Retain the selected identity for retry after a directory sync failure. Preserve read-only reuse of a preprovisioned cache.

A warm reader can see the rename while its publisher is still flushing the directory. Flush the pending name and its contents before the rename. A crash that rolls the rename back then leaves a recoverable candidate with the same fingerprint. This keeps the read-only warm path independent of a publisher lock.

## Verification

- **New or recovered candidate.** When a valid candidate is created or recovered for publication, the candidate is synchronized before promotion and the directory is synchronized before the identity is used.
- **Synchronization fails.** When a file or directory flush fails, startup reports the cause and a later successful attempt can recover the same valid identity.
- **Read-only warm identity.** When the service opens a fully provisioned private read-only cache, it can reuse the canonical fingerprint without mutating the cache.
