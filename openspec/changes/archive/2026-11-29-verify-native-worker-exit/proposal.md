## Why

The packaged crash test infers worker teardown from directory removal. A live process can still hold an unlinked disk and guest memory, so the test can pass while the VM survives.

## What Changes

- Capture test-owned worker and backend identities before interrupting the server.
- Require process or VM termination and path cleanup within the same deadline while an independent service remains usable.

## Capabilities

### New Capabilities

- `packaged-service-verification` — Adds independent evidence of native teardown to packaged verification. This additive requirement shares the capability introduced by the completed, unarchived `test-packaged-ssh-service` proposal.

## Impact

Primarily changes `internal/microvm/real_guest_test.go` and platform-specific test helpers. The production worker-lifetime contract comes from `recover-failed-vms`.
