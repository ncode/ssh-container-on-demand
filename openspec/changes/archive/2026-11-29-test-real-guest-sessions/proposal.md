## Why

The existing lifecycle test launches a helper process. It exercises admission and relay behavior but cannot detect incorrect ownership, devpts permissions or Linux process lifetimes in the guest.

## What Changes

- Add one documented, opt-in Apple silicon smoke-test entry point that runs the signed service and real guest bootstrap.
- Exercise both ext4 and RAM with disposable credentials, real SSH and bounded teardown.
- Retain the fast worker-helper suite for ordinary development.

## Capabilities

### New Capabilities

- `real-vm-verification` covers repeatable real-guest acceptance checks for both storage modes.

### Modified Capabilities

## Impact

Covers the audit’s regression-test recommendation. The harness can be built alongside the changes. Its full acceptance run follows `preserve-oci-rootfs`, `fix-ssh-session-lifecycle`, `recover-failed-vms` and `update-go-security-dependencies`.
