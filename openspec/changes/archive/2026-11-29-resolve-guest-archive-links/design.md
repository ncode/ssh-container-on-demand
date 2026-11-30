## Context

An empty symlink passes admission but fails Linux extraction. Warm archives with forward hard-link chains can require repeated scans and quadratic filesystem work during each boot.

## Goals

Reject empty targets at the common preflight boundary and resolve deferred hard links by dependency during unprivileged extraction.

## Decisions

Validate both the data-bearing link and its surviving aliases. Preserve rooted filesystem operations, literal symlink targets, inode sharing and missing-target/cycle errors. Build a reverse dependency index or resolve the target graph once so link creation takes linear work independent of tar order.

## Verification

1. Exercise empty targets through cold and cached admission for RAM and ext4. Keep relative and absolute nonempty target controls.
2. Cover forward chains, fan-out, missing targets and cycles. Confirm inode equality and a linear bound on guest link attempts.
