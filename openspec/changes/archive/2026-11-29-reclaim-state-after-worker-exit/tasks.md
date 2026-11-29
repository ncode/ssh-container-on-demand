## 1. Prove both sides of the handoff

- [x] 1.1 Add controlled handoff tests for worker exit immediately after acknowledgement and normal worker cleanup. Assert residual state only in the failure case on the baseline.
- [x] 1.2 Replace a test-owned state name with a distinct directory after identity capture. Verify fallback preserves its marker and any unrelated active guest.

## 2. Implement and verify fallback

- [x] 2.1 Pin the verified directory before acknowledgement. Close transferred references on startup failure, cancellation, normal completion and failed handoff.
- [x] 2.2 After reaping, clean residual state through the pinned handle before returning the slot. Preserve the primary worker error and surface fallback failures. Run the existing parent-loss and handoff race tests.
- [x] 2.3 On native Linux KVM and Apple silicon macOS, interrupt only the identified test worker after native allocation. Measure worker, backend, disk and state release within five seconds. Authenticate a replacement and run a command on the surviving sibling.

## Verification

The baseline left the state directory after abrupt worker exit and left the serial log in the displaced original directory after a rename. The updated handoff verifies the device and inode while both processes hold the directory open. The regression tests cover replacement before and after acknowledgement, ordinary exit, parent loss, and cancellation.

In packaged worker-loss tests, Apple silicon tracked the native VM process holding the private disk and Linux KVM tracked the backend holding its VM descriptor. Both released the worker, backend and state within five seconds. Each service admitted and authenticated a replacement while its sibling continued executing commands.
