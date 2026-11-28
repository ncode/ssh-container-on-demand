## Context

`Server.handle` retains the accepted TCP connection, then hands a buffered reader to `proxy.Bridge` after SSH readiness. The bridge returns when either copy finishes. A write blocked on the guest and a read awaiting guest output can both remain pending after the host has observed a client disconnect. The Darwin worker also calls the generic bridge with a different transport.

## Goals / Non-Goals

Detect transport loss at the host TCP boundary during relay. Boot retains its existing buffer and timeout. The five-second teardown clock starts when the local socket can report end-of-stream or reset. An unreachable peer that has sent neither signal falls under TCP's own failure detection.

## Decisions

- Observe terminal events on the original accepted socket without consuming payload bytes. Use host socket facilities that report peer shutdown or reset while unread data remains. Ordinary readability, a full buffer and elapsed idle time are insufficient evidence. A second reader could steal SSH bytes from the boot buffer or relay.
- Keep the observer in the server-side TCP path. Preserve the generic bridge's use by the Darwin guest transport. Arm observation across the handoff to the ready relay so an event already pending is handled.
- Make a single teardown path interrupt both relay endpoints. It must also wake a blocked guest write. Join relay copies and the observer, release any event descriptor, then let the existing worker cancellation, wait and slot-release ordering finish. Account for simultaneous guest EOF, client close and service shutdown.

## Risks / Trade-offs

- The same descriptor number can be reused after close. Bind observation to the owned socket lifetime and finish the observer before it can act on another connection.
- Loopback buffering can make a supposed stalled-write test pass through ordinary EOF. Use a controlled guest endpoint and an explicit write-blocked signal. Verify normal transfer on the same arrangement by resuming the guest and comparing the complete byte stream.
- SSH flow control can absorb a stall before it reaches the host relay. Pair the deterministic blocked-write test with packaged native teardown evidence and record which assertion each test establishes.
