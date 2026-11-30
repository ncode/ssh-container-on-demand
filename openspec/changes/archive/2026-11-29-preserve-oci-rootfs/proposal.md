## Why

The login account currently owns image binaries, layer flattening loses some surviving hard links, and the disk validator counts bytes alone. An image can boot with the wrong permissions or fail to unpack after startup accepts it.

## What Changes

- Restore numeric ownership and safe modes before login in both root filesystem modes.
- Preserve surviving hard links across layer deletions and replacements, including when a previous release populated the cache.
- Use the merged image’s file and block requirements when provisioning ext4.

## Capabilities

### New Capabilities

- `guest-root-filesystem` covers image fidelity from layer merge through guest provisioning and disk capacity checks.

### Modified Capabilities

## Impact

Audit findings 1, 4 and 8. Affects the OCI exporter and cache, guest unpacking, account provisioning boundaries, and host disk planning. Existing images remain the operator input.
