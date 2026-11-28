## Context

testArchiveLifetime currently checks for a missing state directory after killing the service. The worker itself can remove that directory. A process can retain an open disk or guest allocation after unlink. In authenticate, the test learns the worker directory only after a successful SSH command.

## Goals / Non-Goals

Make the live acceptance test detect leaked native resources even when SSH setup or an assertion fails. Attribute each observation to the test-owned guest and preserve simultaneous independent services.

## Decisions

1. Observe the server’s own child and acquire a stable worker identity before relying on SSH or a guest hostname. On Linux capture the Cloud Hypervisor child as well, using pidfds when available or a PID plus verified process start identity. On Apple silicon track the owning worker and establish how the framework releases that VM at process exit. If a separate native owner exists, observe its per-VM lifetime or obtain a native release event. An SSH EOF, shared daemon PID or absent path alone is insufficient evidence.

2. Synchronize interruptions with the intended phase. During boot, require an allocated native guest or started backend and withhold completion of SSH readiness until ownership is recorded. During relay, authenticate first and prove a command works before termination. Keep an independent service and a live session on the same disposable cache. Register bounded cleanup as soon as a process is observed, including setup failure paths.

3. Start one monotonic deadline at parent termination. Within the existing five-second native crash-test allowance require affected process/VM termination and private state removal. Treat an exited child awaiting reap according to the ownership contract and check final reaping where the test owns the child. Keep the survivor serving, then open a fresh connection with its pinned key.

4. Calibrate the observation helper against an isolated stand-in that holds an open resource after unlink. The assertion must report a still-live owner even when the path is gone. Tests may terminate only processes whose captured identity still matches. Keep raw process listings and host details out of failure output.

## Risks / Trade-offs

A short-lived VM can finish before observation. Use event handshakes or a controlled phase barrier and fail the test if observation was never established. A lack of native evidence on a platform must be reported as incomplete validation.
