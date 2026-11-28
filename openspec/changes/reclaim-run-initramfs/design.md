## Context

PrepareInitramfs writes a per-run file containing the cached host identity and returns a deferred unlink. The service can disappear while idle, with no worker to perform cleanup. Both hypervisors take boot inputs through a pathname.

## Goals / Non-Goals

Eliminate the persistent per-run private-key copy after server death. The intentional stable identity in the user cache must remain available to a second server and to future runs.

## Decisions

1. Keep the run archive in an already unlinked, seekable object before writing any key-bearing bytes. On systems using a named temporary file for creation, unlink the empty private file first and abort on unlink failure. Keep the descriptor under explicit server ownership until all child launches finish. This covers death during preparation and with zero workers.
2. Pass a read handle through explicit worker descriptor slots, alongside the existing lifetime and state handles. Use independent reads (for example ReadAt) for concurrent workers. Avoid racing a shared file offset, and pass only the required handles to native child processes. Check startup errors between each transfer and close local duplicates.
3. On Linux, expose a read-only inherited descriptor to Cloud Hypervisor for its normal boot argument. Verify the path is usable after its subprocess setup. On macOS, verify the real framework can consume the descriptor-backed URL. If it needs an ordinary file, materialize the archive only inside an already supervised worker's private directory and hold it until the framework has consumed it. The existing parent-loss watcher and watchdog must own that interval. Never create a named key-bearing archive as an unsupervised fallback.
4. Test two concurrent servers sharing a stable disposable identity. Abruptly end one while idle, during boot and during relay. Bound cleanup by the worker teardown deadline, then verify by pathname inventory and pinned-key SSH that the survivor still operates. Include a preparation interruption before any worker exists.

## Risks / Trade-offs

Native framework path reopening and inherited descriptor remapping need real boot checks. A process-local close does not remove a named file retained by another component. Inspect filesystem state as well as worker exit. Keep raw archives and fixture private keys out of test output.

## Migration Plan

Apply the new ownership model to newly started servers. Previously abandoned archives have no reliable owner marker. Document private, operator-directed cleanup after checking older processes. Avoid automatic global sweeps that could unlink another server's boot input.
