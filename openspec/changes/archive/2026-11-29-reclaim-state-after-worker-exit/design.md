## Context

The worker creates the directory and the server acknowledges a bounded startup message after opening the serial log. Only the worker currently holds the cleanup handle.

## Decisions

Extend the existing handoff so the surviving server holds a reference proven to identify the worker-created directory before it sends the acknowledgement. Transfer the worker-opened descriptor over a private Unix socket, or verify an equivalently pinned identity supplied by the worker. A basename alone is insufficient.

Keep the worker as normal cleanup owner. After Wait returns and before the admission token is returned, inspect the pinned directory and remove residual entries through that handle. Treat already-clean state as success. Remove the directory name only when ownership is still established. Surface cleanup errors alongside worker diagnostics.

## Risks and verification

Kernel-assigned PIDs and pathnames can be reused. Keep ownership evidence live until fallback completes. Exercise the pre-ack and parent-loss cases from assign-worker-state-at-launch alongside worker loss after ack. Limit cleanup to the identified connection.
