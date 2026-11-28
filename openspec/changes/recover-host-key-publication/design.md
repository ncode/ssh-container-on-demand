## Context

stableHostKey currently links a named temporary key to the canonical path. Both names can survive process loss. Existing caches contain a single canonical SSH private key that clients already pin. The run archive is prepared separately.

## Goals / Non-Goals

Keep published fingerprints stable across races and restarts. A newly published active identity must have exactly one service-created directory entry. Recovery also covers a process killed before publication.

## Decisions

1. Serialize cold creation and recovery with a private, stable per-cache advisory lock that is released by the kernel on process exit. Read and validate the canonical key again after taking the lock. Keep its existing path, format and private permissions. Preserve an existing invalid or insecure canonical file and return the diagnostic.

2. In the same private cache directory, write a single protocol-owned pending file with exclusive creation, mode 0600 and no symlink following. Finish writing, validate it, close it successfully, then atomically move it to the canonical name with no replacement. Use the native no-replace rename primitive on each supported OS. A successful move consumes the pending name at publication. If another publisher already installed a canonical key, validate and adopt the winner. Fail safely on unsupported filesystem semantics.

3. A process killed before the move may leave one unpublished candidate. On the next initialization under the lock, inspect only the protocol-owned pending entry. If it is a private, valid regular key and the canonical name is absent, finish publication. Discard an incomplete protocol candidate and retry. When a canonical key exists it wins. Refuse unexpected links, owners or file types. Recovery must not promote a stale candidate over an operator-installed identity. Test permission and I/O failures, concurrency and rotation with disposable credentials.

4. Document the boundary for upgrades. Existing readers can continue to use the canonical file. Operators should finish stopping older publishers before evaluating legacy temporary names. Provide targeted guidance for checking ownership and file identity prior to removing an individually identified leftover, without exposing key bytes or sweeping shared caches.

## Risks / Trade-offs

A lock on a file that is unlinked while waiters hold it permits two writers. Keep the non-secret lock inode stable. Legacy named candidates have no trustworthy ownership journal. Distinguish those from the new protocol’s reserved pending name.
