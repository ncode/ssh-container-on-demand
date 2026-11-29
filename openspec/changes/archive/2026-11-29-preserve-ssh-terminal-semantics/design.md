## Context

`handleSessionChannel` delegates request dispatch to the pinned SSH library. Its one-entry resize queue initially contains the PTY dimensions. A second send can block the dispatcher before it starts `serveSession`. Its PTY writer also normalizes newlines. In `waitSession`, the foreground group ID can outlive the leader PID used in the session lookup.

## Goals / Non-Goals

Preserve existing authentication, per-channel cancellation, terminal creation, stdin EOF semantics, sibling channels and the bounded final drain. Treat shell and exec requests on a PTY consistently.

## Decisions

1. Give the channel adapter access to the raw SSH channel and the PTY request stream. Use channel-local state for the latest accepted dimensions. The request loop must always be able to dispatch shell, exec and close. Coalesce intermediate sizes and apply the latest size at PTY startup with synchronization that also covers a concurrent resize. The default handler’s synchronous pre-start resize send cannot satisfy this contract.

2. Forward bytes read from the PTY master through the raw channel data stream. Terminal line discipline owns output processing. Keep status and channel control requests on their existing path. Reuse the direct-child wait and the bounded final drain so final output and exit status remain ordered.

3. Associate foreground cleanup with the owned terminal session while the direct child identity is still held. A group ID is not proof that a process with that PID exists. Capture foreground membership safely and signal only verified owned jobs. For example, acquire stable Linux process handles for surviving members and verify group and session membership before signaling them. Account for foreground changes during cancellation. Release handles and reap the direct child after signaling finishes.

## Risks / Trade-offs

Resize arrival can race shell startup or channel close. Exercise both orderings with an explicit barrier and a sibling connection channel. Byte tests must compare literal byte slices. Stripping carriage returns would conceal the original defect.
