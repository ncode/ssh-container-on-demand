## Why

Review findings 6, 7 at `26219d3`. An empty symlink passes admission but fails Linux extraction. Warm archives with forward hard-link chains can require repeated scans and quadratic filesystem work during each boot.

## What Changes

Reject empty targets at the common preflight boundary and resolve deferred hard links by dependency during unprivileged extraction.

## Capabilities

### Modified Capabilities

- `guest-root-filesystem` — Representable symlink targets. Bounded hard-link materialization.

## Impact

Exercise empty targets through cold and cached admission for RAM and ext4. Keep relative and absolute nonempty target controls. Cover forward chains, fan-out, missing targets and cycles. Confirm inode equality and a linear bound on guest link attempts.
