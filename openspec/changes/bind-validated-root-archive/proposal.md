## Why

Review findings 3 at `26219d3`. Both native backends reopen a cache pathname after admission validated an earlier inode. Eviction prevents new logins and atomic replacement changes the selected filesystem.

## What Changes

Keep one read-only regular archive open for the full service generation and pass it to every worker and native backend.

## Capabilities

### Modified Capabilities

- `guest-root-filesystem` — Validated image identity through launch.

## Impact

Change size checks, both planners, server lifetime and both worker backends to consume the same selected file. Update all private handoff callers. Exercise concurrent packaged admissions after replacement and unlink; verify the selected archive remains usable, and a fresh service validates its own selection.
