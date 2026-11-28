## Why

Review findings 8, 9 at `26219d3`. A named pipe configured as the public key can block shutdown indefinitely. Storage inspection and ext4 probe formatting ignore cancellation, and the listener can be announced after cancellation.

## What Changes

Read the configured key from a nonblocking regular-file handle under an explicit size bound. Propagate startup cancellation through storage planning, formatting and listener creation.

## Capabilities

### Modified Capabilities

- `guest-boot-preflight` — Bounded public key acquisition. Cancellable storage admission.

## Impact

Exercise a named pipe without a writer, a normal key and an oversized key. Report the configuration setting and terminate promptly. Check cancellation in archive scanning, planning, ext4 formatting and listener publication. Verify no readiness message and no retained probe on canceled startup.
