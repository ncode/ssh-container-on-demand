## Why

Review finding 11 at `8088bbe`. Ext4 admission formats a named sparse probe and depends on normal process cleanup. An interrupted startup can leave both its temporary directory and allocated metadata blocks.

## What Changes

- Give probe blocks a lifetime bounded by the formatting process.
- Keep capacity measurements and real private disk creation consistent across success, cancellation and formatter errors.

## Capabilities

### New Capabilities

- `guest-root-filesystem` — Give probe blocks a lifetime bounded by the formatting process.

## Impact

Ext4 formatting, superblock accounting and startup interruption tests on both host platforms.
