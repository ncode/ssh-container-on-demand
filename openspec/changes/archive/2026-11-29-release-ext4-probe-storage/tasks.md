## 1. Move the probe to lifetime-bound storage

- [x] 1.1 Exercise formatting failure, successful capacity measurement and early return after verifying the superblock. Compare existing free-block and inode accounting.
- [x] 1.2 Adapt formatting and measurement to a held descriptor. Remove the probe name before any space allocation and retain named disk creation for actual guests.

## 2. Verify crash and concurrent cleanup

- [x] 2.1 Pause a test formatter after actual blocks are allocated and again after formatting. End that process and verify on a controlled filesystem that the last reference and allocated probe blocks are released without restart.
- [x] 2.2 Run two concurrent preflights and preserve the surviving one. Verify measurements across both ext4 block geometries on Linux and macOS, then boot a guest from a normal private disk.

## Verification

On a dedicated Linux tmpfs the previous formatter retained a directory entry for a populated probe. With the fix, killing a formatter after its first allocation reclaimed 4,096 bytes. Killing it after formatting reclaimed 10,825,728 bytes. In both cases a concurrent probe retained its 33,615,872 allocated bytes, finished its capacity measurement and returned the filesystem to its initial free-block count. Linux and macOS compared free blocks and inodes with named disks at 160 MiB and 512 MiB, checked failure and insufficient-capacity returns, and booted guests from normal private ext4 disks.
