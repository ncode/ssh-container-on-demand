## Why

An early terminal resize can stall shell dispatch. The PTY relay also modifies application output, and channel closure can leave a foreground pipeline running after its group leader exits.

## What Changes

- Handle terminal dimensions from PTY allocation through shell or command startup.
- Relay exact PTY master bytes, including when output processing is disabled.
- Reap a channel’s foreground job even after its group leader has been collected.

## Capabilities

### New Capabilities

- `guest-ssh-sessions` — Add ordering, byte fidelity and foreground cleanup requirements to the capability introduced by `fix-ssh-session-lifecycle` and extended by `bound-pty-output-drain`.

## Impact

The guest SSH channel adapter and PTY handling in `internal/guestbootstrap/ssh_linux.go`, the pinned SSH session handler and packaged guest tests.
