## Why

An image with 64,999 sibling directories can pass the host planner but fail to unpack because the formatter disables the ext4 features for large indexed directory link counts.

## What Changes

Use the same formatter features for the probe and the worker disk. Enable directory indexes and large subdirectory counts. Keep the current per-inode hard-link limit on nondirectories and the current byte, block and inode checks.

## Capabilities

### Modified Capabilities

- `guest-root-filesystem` — Support large immediate subdirectory counts on private ext4 disks.

## Impact

Verify the formatted ext4 superblock enables directory indexing and large subdirectory counts on probe and worker formats. Exercise a packaged disk guest with 64,999 sibling directories and verify the extracted count, retaining the existing hard-link ceiling tests.
