## Context

The host closes a working guest connection every 250 ms if its identification string is delayed. Retrying on the same schedule can exhaust a much longer boot timeout.

## Decisions

Keep fast retries for unavailable sockets. Increase the banner window on consecutive read timeouts, bounded by the remaining boot deadline. Interrupt an outstanding read on shutdown or worker exit. A successful probe hands its buffered reader to the relay.

## Verification

- When each connection receives its SSH identification after 350 ms and the boot budget is two seconds, verify that the relay receives the complete identification within the budget.
- When the worker exits or the boot context is canceled while the socket is silent, verify that the waiter returns the matching cause promptly.
- When the endpoint closes before sending an identification or remains silent through the boot deadline, verify that an early close permits retry and the overall deadline releases the attempt.
