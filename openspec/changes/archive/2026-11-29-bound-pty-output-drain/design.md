## Context

runTerminal starts a waiter, but blocks in the output copy before consuming the result. waitSession disarms process-group cancellation when it can reap the direct child. Process-group signalling and terminal I/O have different ownership intervals.

## Goals / Non-Goals

Deliver the real exit status to a connected, reading client. Keep interactive input, resize events, and channel-scoped foreground cleanup working during a live session.

## Decisions

1. Coordinate direct-child completion, end of terminal output and channel closure as separate events. Start the final drain timer at direct-child exit, using the existing one-second command drain interval. Drain immediately available output such as a final prompt or marker. A descendant can hold the slave indefinitely.

2. Give the session handler ownership of closing the PTY master through the end of the relay. Keep the existing protection against signalling a reused process-group ID after reap. Channel closure during the post-exit interval can interrupt terminal I/O without signalling a reaped command. Arrange close, channel writes, input copy and resize shutdown so a blocked copier cannot hold cleanup open. Preserve genuine start and wait errors.

3. Test through the packaged SSH service. Use a benign fixture whose descendant survives terminal hangup, retains the slave and signals readiness before the direct shell exits. Use a sibling channel and a bounded assertion to observe completion while the descendant still lives. Short-lived nested PTY probes alone cannot distinguish these states.

## Risks / Trade-offs

Closing the master too early drops final output. Check a marker written before exit and normal output through EOF. A stalled client may prevent delivery of status on its own transport. Exercise channel cancellation separately from successful delivery to a reading client.
