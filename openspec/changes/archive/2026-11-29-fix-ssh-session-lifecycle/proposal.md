## Why

The SSH banner ends the host’s boot timeout while authentication can still stall. In a running guest, closing a channel can leave its command alive, adopted children go unreaped, and the login account cannot allocate a nested terminal.

## What Changes

- Bound the SSH authentication phase and preserve idle authenticated connections.
- Tie foreground commands to the requesting channel and reap exited orphans under PID 1.
- Make the guest PTY allocator usable from inside the shell.

## Capabilities

### New Capabilities

- `guest-ssh-sessions` covers authentication lifetime, command ownership, orphan reaping and terminal allocation.

### Modified Capabilities

## Impact

Audit findings 3, 5 and 7. Affects the guest SSH server, bootstrap and devpts mount. Apply after `update-go-security-dependencies` to use the tested SSH library. Coordinate PID 1 error handling with `recover-failed-vms`.
