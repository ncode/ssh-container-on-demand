## Why

The ext4 planner budgets disk blocks for symlinks that cannot fit in one filesystem block. It also omits the filesystem’s per-inode hard-link count, so layouts with enough space can still fail during extraction.

## What Changes

- Check the encoded symlink target length against the block size used by the formatter.
- Count names per shared inode and reject ext4 layouts that exceed the link-count limit before listening.

## Capabilities

### New Capabilities

- `guest-root-filesystem` — Extend the disk admission guarantee in `preserve-oci-rootfs`.

## Impact

Ext4 layout planning and formatting in `internal/microvm/disk.go`, flattened archive fixtures and service startup diagnostics.
