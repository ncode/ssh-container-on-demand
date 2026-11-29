## Context

runTerminal copies the PTY master into the SSH channel and starts a wall-clock timer after the direct child exits. A blocked channel write currently spends the same timer budget as waiting for an idle slave.

## Decisions

Separate terminal reads from delivery state. Keep a bounded chunk in flight. At direct exit, identify the terminal bytes already queued and those held by the relay, with synchronization around any pending read. Retire the idle-slave wait once those bytes drain or the existing idle bound expires. Do not spend that bound on a pending SSH write.

Finish delivering the identified bytes before sending exit status and closing the channel. Explicit channel or transport cancellation must interrupt both ends and join their relays. A descendant continuing to write must not extend the final drain indefinitely.

## Risks and verification

A stalled but connected client may keep its channel pending while it resumes consumption. Keep buffering bounded and leave sibling channels operational. Use an explicit receive-window gate in the test so a short write to a kernel buffer cannot accidentally satisfy the scenario.
