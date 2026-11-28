## Context

The serving process creates each private directory and spawns a worker that owns native VM resources. The host reads the serial tail on a boot failure. The hidden worker command bypasses user configuration.

## Goals / Non-Goals

Handle abrupt loss of the parent while a worker is starting or serving. Scope deletion to that worker’s own private state. Machine power loss and concurrent loss of both processes are outside the parent-liveness guarantee.

## Decisions

1. **Pass a parent-liveness pipe at spawn.** The server holds the only write end. The worker receives the read end via an inherited descriptor and starts watching it before disk formatting or native VM startup. Close unused copies on every start and error path. EOF survives a parent crash and avoids PID polling or PID reuse. Normal shutdown retains the parent’s cancel, wait and cleanup behavior.
2. **Give cleanup a bounded owner.** On parent loss, the worker stops admission, closes relay sockets and attempts a bounded VM stop. If native startup or stop is blocked, arrange independent process termination and removal of the worker-owned state. Bind cleanup authority to the directory created for that spawn. An arbitrary positional path is insufficient authority for recursive deletion. Parent and worker cleanup must tolerate racing or already-removed state. While the parent is alive, keep boot diagnostics available until it has read the failure or transmit the cause before removal.
3. **Power off on a fatal bootstrap result.** Have PID 1 log the failing stage to the earliest available console, then request Linux power-off. Preserve failures from unpack, account setup and SSH listener initialization, including when the SSH service is a supervised child. The host already observes worker exit during readiness probing. Use that path to return bounded diagnostics promptly and release the slot. Keep the timeout as the fallback for a genuinely unresponsive guest.
4. **Return configuration errors through Cobra.** Make configuration loading return its error, identify the selected file or search location, and wrap the underlying read or parse error. Use an error-returning pre-run hook with a single reporting site and nonzero exit. Preserve the hidden worker’s configuration bypass when changing the parent hook. Direct process termination in the loader prevents caller tests and discards the useful cause.

## Risks / Trade-offs

Abrupt termination can race with the handoff of descriptors, state cleanup or the startup of native resources. Synchronize subprocess tests at explicit lifecycle milestones. Run them with private state and a separate unaffected worker. Retain the fake-worker cases for normal cancellation and capacity.

## Migration Plan

Deploy parent, worker and guest bootstrap in one signed build. No configuration migration is required.
