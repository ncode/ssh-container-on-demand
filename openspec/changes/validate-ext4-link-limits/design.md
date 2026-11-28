## Context

`planRootDisk` currently treats every long symlink as additional allocatable blocks and charges a hard link only for the directory entry. The formatter uses 1 KiB blocks below 512 MiB and 4 KiB blocks from 512 MiB upward.

## Goals / Non-Goals

Enforce ext4 representation limits on the flattened filesystem. Retain the existing inode, free-block and guest-provisioning reserves. RAM roots use their own admission policy.

## Decisions

1. Keep the planner and formatter in agreement about filesystem geometry. Use the byte length of the tar link target plus its terminating NUL. Require that value to fit one selected ext4 block. Charge any needed storage only after checking representability. Measure bytes for multibyte targets.

2. Use the final flattened tar as the source for inode identities. Count the data-bearing entry as the first name. Accumulate hard-link names against their resolved representative even if the representative is emitted later. Independent files with equal contents have distinct identities. Discarded lower-layer names have already been removed by this stage.

3. Reject the 65,001st name of a shared file inode and distinguish this error from disk exhaustion. A larger block size can make a long symlink representable. Additional free blocks do not raise the ext4 link-count limit. Report only the affected entry and relevant count or size.

## Risks / Trade-offs

A naïve rescan for each alias makes dense images expensive. Use bounded counts or the exporter’s canonical hard-link representation and test reordered headers. Verify both sides of the formatter’s block-size threshold.
