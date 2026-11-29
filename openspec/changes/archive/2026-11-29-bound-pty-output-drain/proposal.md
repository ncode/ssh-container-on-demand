## Why

A PTY command can finish while the SSH handler is still reading from a terminal held open by a descendant. The client can wait indefinitely for an exit status, even after the direct shell has exited.

## What Changes

- Return the direct shell’s status after a bounded final PTY drain.
- Exercise channel closure during the drain and verify that a second channel on the same connection stays usable.

## Capabilities

### New Capabilities

- `guest-ssh-sessions` — Adds bounded completion to the existing terminal and channel lifetime requirements. This additive requirement shares the capability introduced by the completed, unarchived `fix-ssh-session-lifecycle` proposal.

## Impact

Changes the PTY path in `internal/guestbootstrap/ssh_linux.go` and the packaged SSH tests. The non-PTY exit-status tests provide a compatibility check.
