## Context

runWorkerVM resolves resources before preparing its disk and constructing the backend command. The existing delegated-memory test changes a limit between service startup and admission, before disk preparation.

## Decisions

Continue early validation to avoid unnecessary formatting. Reuse the same verified capacity resolver against the worker’s already resolved MemoryMiB at the final launch boundary, after disk preparation and all potentially lengthy setup. Preserve the chosen automatic allocation.

Introduce a deterministic test boundary at the last pre-launch step and count backend invocations. Distinguish an insufficient verified ceiling from failure to discover it, and return both through normal worker teardown.

## Risks and verification

Capacity is a snapshot. Keep the final check adjacent to backend start, with no filesystem formatting or network work between them. This proposal covers per-VM launch admission and does not reserve memory for concurrent guests.
