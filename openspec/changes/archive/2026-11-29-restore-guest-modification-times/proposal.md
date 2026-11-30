## Why

Extracted files receive boot-time timestamps, which can reverse source and build-target ordering for tools inside the guest.

## What Changes

The guest SHALL restore archived modification times for regular files and explicitly archived directories in both storage modes, including the shared inode of a hard-linked file.

## Capabilities

### Modified Capabilities

- `guest-root-filesystem` gains the requirement “Regular files and directories retain image modification times”.

## Impact

Preserve numeric ownership, safe mode bits and existing link handling. Implicit directories carry no image timestamp guarantee.
