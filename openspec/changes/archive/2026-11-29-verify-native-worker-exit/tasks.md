## 1. Establish independent native observations

- [x] 1.1 Introduce test-owned process observations with identity-reuse protection. Capture the worker before SSH authentication. Capture the actual hypervisor process on Linux and establish the observable lifetime/ownership of the per-VM allocation on Apple silicon.
- [x] 1.2 Add a bounded negative control in which an isolated stand-in survives deletion of its own state directory. Verify the assertion fails for a live owner and passes after termination, including when an observed PID is no longer the same process.

## 2. Exercise the crash and partial-start paths

- [x] 2.1 Synchronize boot-phase termination after native allocation but before readiness. Synchronize relay-phase termination after a successful guest command. Require native termination, worker exit and directory disappearance under one five-second deadline in both cases.
- [x] 2.2 Register cleanup before the first fallible handshake or hostname lookup. Exercise interrupted authentication or an early assertion and verify only the recorded test-owned resources are reaped.
- [x] 2.3 Run packaged tests on native Linux KVM and Apple silicon. Verify the independent session, a fresh pinned login, graceful shutdown and the ordinary hardware-independent suite. If the stronger test reveals a worker/backend lifetime defect, fix the owning teardown path and rerun the same checks.

Both native packaged suites and race suites passed. Linux checked the Cloud Hypervisor child by process start time; Apple silicon identified the per-VM Virtualization.framework process holding the private disk. The focused boot and authenticated-relay runs released the worker, VM owner and state in 31 ms on Linux and 11 ms on Apple silicon. The unlinked live-owner control failed until the owner exited. Interrupted authentication cleaned the same resources and the independent service accepted a new pinned login.
