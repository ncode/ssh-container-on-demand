## 1. Check target size and inode aliases

- [x] 1.1 Add tar fixtures for 1,023-, 1,024- and 1,104-byte targets on a 1 KiB layout and the corresponding 4 KiB boundaries. Include a multibyte target and verify the ext4 block size on either side of 512 MiB.
- [x] 1.2 Add two otherwise sufficient fixtures at 65,000 and 65,001 total names for one inode. Cover forward aliases in tar order, two different inodes with identical contents, and lower-layer names removed or replaced before export.

## 2. Wire link limits into pre-listen admission

- [x] 2.1 Calculate target bytes including NUL and count aliases per representative inode from the final archive. Share or verify the formatter’s geometry. Preserve existing free-space and inode checks.
- [x] 2.2 Check the startup error identifies the entry, required value, limit and relevant storage setting. Verify warm and cold preparation agree and an invalid ext4 layout never opens the listener.

## 3. Verify extraction on a formatted guest disk

- [x] 3.1 Boot an accepted link-boundary image, read back the symlink target and check the shared inode and link count inside the guest. Exercise RAM-root admission with the same long-target image to ensure the ext4 block constraint is scoped to disk mode.

The previous planner admitted oversized targets and the 65,001st name. The fixtures read the formatter’s superblock at 160, 511 and 512 MiB and checked byte lengths including a multibyte target. On Apple silicon and Linux KVM, cold and warm invalid layouts failed before listening. Both packaged guests read back a 4,095-byte ext4 target and reported 65,000 links on the shared inode after a layer replacement and a whiteout. The independent file had one link. A 1,104-byte target booted intact in RAM and on the 4 KiB layout. Both native suites and race suites passed.
