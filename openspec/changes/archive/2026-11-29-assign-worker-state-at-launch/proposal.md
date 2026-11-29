## Why

The server names a private connection directory before a worker can own it. Abrupt parent loss in that interval leaves a directory and possibly an empty serial log behind.

## What Changes

- Transfer responsibility for allocating connection state to a live owner that can observe server loss.
- Make worker startup, state handoff, diagnostics and cancellation share the same ownership contract from admission through relay.

## Capabilities

### New Capabilities

- `service-lifecycle` — Extend the parent-loss guarantees in `recover-failed-vms` to the interval before native allocation.

## Impact

`Server.handle`, the private worker command, inherited descriptors, platform worker setup and both worker-substitute and packaged tests.
