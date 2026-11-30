## Why

After a guest becomes ready, its relay can be stuck writing to the guest while waiting for output in the other direction. An observable client disconnect can then leave the worker running and its connection slot occupied.

## What Changes

- End the affected relay when the host TCP stack reports peer shutdown or reset, even if neither copy operation can make progress.
- Reap the worker and release its guest, private state and slot within the existing five-second teardown target. Preserve healthy idle sessions and byte delivery when temporary backpressure clears.
- Verify these outcomes through the listener and packaged service on Linux and macOS.

## Capabilities

### New Capabilities

- `service-lifecycle` — Extend the lifecycle guarantees in `assign-worker-state-at-launch` to client disconnects during a blocked relay.

## Impact

The accepted TCP connection in `Server.handle`, its boot buffer, `internal/proxy.Bridge`, and the service lifecycle and packaged guest tests.
