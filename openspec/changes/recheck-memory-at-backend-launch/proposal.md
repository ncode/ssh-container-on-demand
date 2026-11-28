## Why

Review finding 4 at `8088bbe`. A Linux worker can spend substantial time formatting its private disk after checking the cgroup ceiling. Its earlier allocation decision can already be invalid when it starts the backend.

## What Changes

- Retain the early resource check and check the resolved allocation again at the native launch boundary.
- Reject a reduced or indeterminate ceiling, clean up the attempt and make its slot reusable.

## Capabilities

### New Capabilities

- `guest-boot-preflight` — Retain the early resource check and check the resolved allocation again at the native launch boundary.

## Impact

Linux worker setup, the shared capacity resolver and private-namespace admission tests.
