## Why

The temporary initramfs contains the stable SSH host private key. Its pathname survives abrupt server exit because cleanup currently depends on a deferred function in the serving process.

## What Changes

- Make ownership of the key-bearing boot image survive abrupt parent loss during preparation, idle service and guest use.
- Preserve the cached host identity and isolate simultaneous servers. Verify cleanup by filesystem inspection using disposable credentials.

## Capabilities

### New Capabilities

### Modified Capabilities

- `disposable-ssh-guests` Defines the lifetime of the per-run boot image across shutdown, crash and concurrent server operation.

## Impact

Touches `PrepareInitramfs`, command startup, worker descriptor transfer and both native boot loaders. The test of concurrent servers builds on the existing worker-lifetime coverage.
