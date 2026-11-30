## Why

On first startup, the service writes a private host key to a temporary name, hard-links it to its stable name and defers removal. Abrupt exit can leave a second name for the active identity even after the operator rotates the canonical key.

## What Changes

- Publish the first key with a single atomic move and serialize recovery by cache.
- Exercise concurrent initializers, interrupted publication, restarts and operator rotation using disposable identities.

## Capabilities

### Modified Capabilities

- `disposable-ssh-guests` — Adds first-publication and recovery guarantees for the stable SSH host identity.

## Impact

Changes `stableHostKey` in `internal/microvm/initramfs.go`, cache tests and migration guidance. The anonymous per-run boot archive has its own lifecycle.
