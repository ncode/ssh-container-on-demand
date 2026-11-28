## Why

The Linux boot-crash test can interrupt a hypervisor before it allocates a VM. The teardown assertion also leaves a surviving test-owned process running after reporting a failure.

## What Changes

- Synchronize boot interruption with positive evidence that this worker owns an allocated VM before guest SSH readiness.
- After recording teardown failure, bound fallback cleanup to the affected test-owned processes and state. Check the same cleanup path after early fixture failure.

## Capabilities

### New Capabilities

- `packaged-service-verification` — Strengthen the crash and interrupted-setup checks introduced by `verify-native-worker-exit`.

## Impact

Packaged verification in `internal/microvm/real_guest_test.go` and the native owner test helpers on Linux and Apple silicon. Coordinate the state lookup with `assign-worker-state-at-launch`.
