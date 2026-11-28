## Why

A Linux x86-64 application passes the current kernel check. Separately, a 512 MiB guest measured 61,932 tmpfs inodes, although archive-byte sizing admits a root with 65,000 empty files.

## What Changes

- Validate the PVH entry required by the x86-64 backend before image preparation.
- Size RAM roots from final inode and data-page needs, provision the corresponding tmpfs limits and reject an insufficient configuration before listening.

## Capabilities

### New Capabilities

- `guest-boot-preflight` Defines host-side kernel and RAM admission and the matching guest mount capacity.

### Modified Capabilities

## Impact

Touches `KernelPath`, `NewServer`, resource resolution, worker boot parameters, guest tmpfs mounting and configuration documentation. Consume the same flattened image on cache hits and misses.
