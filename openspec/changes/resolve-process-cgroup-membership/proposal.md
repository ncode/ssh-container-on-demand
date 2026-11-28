## Why

Linux memory admission can select a sibling cgroup when its name differs only in trailing whitespace. An unrelated bind mount can also contribute a false ceiling when its directory layout resembles the service’s hierarchy.

## What Changes

- Preserve the process membership pathname as reported by the kernel.
- Resolve which mounted view actually contains the process and apply its visible ancestor limits at startup and worker launch.

## Capabilities

### New Capabilities

- `guest-boot-preflight` — Apply memory ceilings to the exact process membership. Extends `enforce-linux-cgroup-memory-ceilings`.

## Impact

Linux memory discovery in `internal/microvm/cgroup.go`, its filesystem fixtures and the delegated admission check.
