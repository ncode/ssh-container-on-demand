## Context

The service already has a signal-aware context. Initramfs preparation calls stableHostKey and publication takes an exclusive lock. The OCI cache already has a context-aware flock retry.

## Decisions

Carry the service context through the real startup call chain. Use cancellable acquisition on the existing identity lock. Check cancellation both before adoption of the lock and after acquisition before changing cache state, including when release and cancellation coincide.

Keep the locked re-read of canonical and pending identities. Once a publication mutation begins, finish or leave a recoverable pending entry using the existing atomic protocol. A waiter that never acquired ownership must only close its own descriptors.

## Risks and verification

A cancellation check in a retry loop alone misses immediate acquisition after cancellation. Verify that boundary separately. Keep warm read-only canonical reuse independent of writable coordination.
