## Why

Both real guest storage modes returned SSH status 1 for a shell that exited 0 while its child held stdout open. Both also authenticated clients with a dangling `/bin/sh`, then failed every command.

## What Changes

- Return the foreground shell’s actual exit status across bounded output cleanup.
- Detect an unusable shell as the configured login user during guest initialization and surface the cause through the existing boot-failure path.

## Capabilities

### New Capabilities

### Modified Capabilities

- `disposable-ssh-guests` Defines the command result after output drain and the conditions under which a guest may advertise shell readiness.

## Impact

Touches `internal/guestbootstrap/ssh_linux.go`, `main_linux.go` and real-guest fixtures. Use `test-packaged-ssh-service` for the final acceptance run.
