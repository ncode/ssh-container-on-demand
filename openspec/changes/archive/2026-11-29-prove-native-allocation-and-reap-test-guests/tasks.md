## 1. Establish guest-specific allocation evidence

- [x] 1.1 Integrate with the worker-state handoff from `assign-worker-state-at-launch`. Add a control where the backend process exists but has not allocated a VM. Require the observer to keep waiting or report observation timeout.
- [x] 1.2 Implement positive Linux allocation evidence tied to the recorded backend and retain per-VM ownership observation on Apple silicon. Withhold SSH readiness and verify allocation and liveness immediately before parent termination.

## 2. Repair failure-path cleanup

- [x] 2.1 Use a disposable stand-in that holds an unlinked resource past the assertion deadline. Verify the original assertion still reports failure and that fallback cleanup then terminates the owned survivor within a separate finite budget.
- [x] 2.2 Register cleanup for partial setup before the first fallible handshake. Cover interrupted authentication, reused PID, replaced directory and an unverified owner. Check direct-child reaping and survival of unrelated controls.

## 3. Confirm native crash guarantees

- [x] 3.1 Run boot and authenticated-relay interruptions on Linux KVM and Apple silicon. Require worker exit, release of the specific VM and state disappearance under the same five-second deadline. Verify the independent session and a fresh pinned login.
- [x] 3.2 Run the hardware-independent negative controls and race suite. Record allocation evidence type, observed teardown time, original failure versus fallback outcome and any platform visibility limitation without publishing raw process listings.

## Verification

On Linux KVM the pre-allocation stand-in failed the old observer. The new observer waited through the negative-control deadline and saw a VM descriptor in the real backend process before interruption. On Apple silicon the observer matched the per-VM process holding the guest’s private disk. Each observer confirmed the same owner immediately before killing the service. Boot and relay teardown took 11 ms on Linux and 12 ms on Apple silicon, with the independent guest and a fresh pinned login passing.

On both hosts the live unlinked-resource control exceeded its assertion deadline, retained its original outstanding-owner diagnostic, then terminated and reaped the verified child. Linux used a pidfd and macOS used the task audit token. Changed or incomplete identities and a replacement directory survived fallback. The full race and packaged suites passed on both platforms, including interrupted authentication. The native checks require visibility into the test worker and backend.
