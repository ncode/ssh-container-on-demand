## Context

The Linux observer records a hypervisor PID and start time on exec. The current fallback closes the connection and waits again. Apple silicon already has a per-VM observer tied to the private disk. Changes to worker-state handoff affect how the test discovers the directory.

## Goals / Non-Goals

Separate proof that a VM was allocated from proof that it later exited. Preserve the five-second teardown assertion, the independent live guest and the original failure if fallback cleanup succeeds.

## Decisions

1. Capture the worker and backend identities before authentication. On Linux, tie the backend identity to positive KVM VM allocation, for example by observing a VM descriptor owned by that process. A guest-emitted, per-boot marker before SSH readiness is an alternative where descriptor visibility is unavailable. Merely opening the KVM device or starting the executable does not establish allocation. Keep readiness gated and recheck liveness at interruption.

2. Use a single monotonic deadline from parent termination for the worker, native owner and state. Record which identity or directory is outstanding before attempting fallback cleanup. Use a separate finite cleanup budget so a fallback success cannot convert a failed assertion into a pass.

3. Register cleanup as soon as each owned resource is acquired. Close the connection and stop the test-owned service, then use stable process handles or a platform ownership mechanism for any remaining verified worker or native VM. Reap direct children and check disappearance of other owners. Compare directory identity before removal. If ownership cannot be established, preserve the resource and fail with a sanitized diagnostic.

4. Use the handoff defined by `assign-worker-state-at-launch` to discover the affected state. For Apple silicon, continue correlating the separate framework process with the test guest’s disk. Use a distinct service sharing the cache as an independent survival check.

## Risks / Trade-offs

PID or pathname reuse can occur between observation and cleanup. Exercise changed identities and replacement directories with isolated controls. Permission failures during observation produce an explicit failed or incomplete native check. Timing sleeps alone cannot identify the allocation phase.
