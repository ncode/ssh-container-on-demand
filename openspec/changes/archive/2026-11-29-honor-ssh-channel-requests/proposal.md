## Why

Review findings 6, 7 at `8088bbe`. The server acknowledges PTY modes that never reach the terminal. It also reports success for environment and agent-forwarding requests whose effects the guest does not provide.

## What Changes

- Apply supported SSH terminal settings to the slave before acknowledging allocation.
- Return failure for unsupported environment and agent requests that ask for a reply. Preserve the fixed login environment and per-channel state.

## Capabilities

### New Capabilities

- `guest-ssh-sessions` — Apply supported SSH terminal settings to the slave before acknowledging allocation.

## Impact

Guest SSH request dispatch, terminal setup and packaged request/response tests.
