## Why

Review finding 1 at `8088bbe`. A worker that dies after handoff cannot run its deferred cleanup. The surviving server reaps the process and releases its slot while private disk blocks, the serial log and the state directory can remain on the host.

## What Changes

- Give the server a verified reference to the connection state before it acknowledges handoff.
- After reaping, finish any outstanding cleanup within the existing five-second teardown target. Preserve other guests and replacement directories.

## Capabilities

### New Capabilities

- `service-lifecycle` — Give the server a verified reference to the connection state before it acknowledges handoff.

## Impact

Server.handle, the private worker handoff and native ownership tests on Linux and macOS.
