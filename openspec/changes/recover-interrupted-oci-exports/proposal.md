## Why

Killing a process during a cold OCI export bypasses deferred cleanup. Each retry can leave another partial archive of up to 1 GiB in the persistent cache.

## What Changes

- Give new staging files a recoverable owner and recover abandoned work during later cache preparation, including preparation of another digest.
- Preserve atomic publication and active readers and writers. Document how to identify older untracked staging data during an offline upgrade.

## Capabilities

### New Capabilities

- `oci-layer-index` — Extend the cache publication lifecycle introduced by `correct-oci-layer-index`.

## Impact

`prepareCachedRootFS` in `internal/microvm/oci.go`, local cache layout, simultaneous cold starts and upgrade documentation.
