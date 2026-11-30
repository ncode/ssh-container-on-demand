## Why

Linux memory admission accepts a direct cgroup view when the expected directory exists. A mount covering that directory can expose a different group's limits at the same pathname, allowing a guest larger than its governing ceiling or rejecting a guest that fits.

## What Changes

- Verify which mount supplies the cgroup data used to compute capacity at startup and again in the worker.
- Use an independently verified view when a mount obscures the governing group. Report a capacity-discovery error when the active ceiling cannot be established.
- Exercise both directions of error with stricter and looser covering limits, and verify the result at both admission points.

## Capabilities

### New Capabilities

- `guest-boot-preflight` — Extend `resolve-process-cgroup-membership` to mounts covering the resolved membership path or its governing files.

## Impact

Linux memory discovery in `internal/microvm/cgroup.go`, its operating-system access in `worker_linux.go`, cgroup fixtures and Linux admission checks.
