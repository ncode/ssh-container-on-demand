## Context

The host relays an encrypted SSH transport after probing the guest banner. The guest library exposes a connection-scoped context to each channel. PID 1 currently also runs SSH handlers that wait for their direct child processes.

## Goals / Non-Goals

Use authentication evidence available inside the guest. Keep the existing host boot timeout and public-key policy. A channel owns its foreground work. An authenticated transport may stay idle between channels.

## Decisions

1. **Time the handshake inside the guest.** Start an absolute 30-second timer when the guest accepts each vsock connection. Use a close-on-expiry timer or equivalent wrapper that survives the SSH library’s per-I/O deadline resets. Disarm it only after the signed public-key authentication succeeds. The verified public-key callback in the patched dependency provides that boundary. Public-key eligibility checks can run before the client proves key possession. Stop the timer on every close and serialize expiration with authentication so exactly one outcome wins. The production timeout is fixed and documented. Exercise shorter intervals through a test seam.
2. **Own cancellation at the session-channel handler.** Derive a channel-scoped context from the connection and cancel it when the channel’s SSH request stream closes. The default session handler returns at that boundary. Preserve its command, PTY and resize handling. A stdin half-close is a valid way to finish input. Give the non-PTY command its own process group. For a PTY, account for job control and the terminal’s active foreground group as well as its session leader. Target only processes owned by that channel, bound termination, unblock relay I/O and have one waiter deliver the child’s status. Test natural exit racing with close.
3. **Give PID 1 one wait loop.** Complete initialization, then run the SSH service as a supervised child of the bootstrap. PID 1 waits for its service and adopted orphans. The SSH service remains the sole waiter for its direct commands. A process-wide wait loop in the same process as command handlers can consume their exit statuses. Preserve serial diagnostics and propagate fatal service startup to PID 1 for shutdown.
4. **Expose the existing devpts instance.** Provide a usable PTY clone node in the chroot, for example by linking /dev/ptmx to pts/ptmx with the devpts clone-node mode enabled. Preserve slave ownership for the configured user, terminal resize behavior and the restricted device mount.

## Risks / Trade-offs

Channel cancellation and transport shutdown can arrive together. Exercise close paths under the race detector where supported, and verify that one channel cannot terminate a sibling job. Check process identity when signaling to avoid targeting a reused process group.

## Migration Plan

Land the dependency update first. Coordinate the PID 1 supervisor exit path with the fatal-boot handling in `recover-failed-vms`. The rebuilt bootstrap takes effect for newly started servers.
