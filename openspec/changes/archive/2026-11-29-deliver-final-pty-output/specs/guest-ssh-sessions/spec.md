## Purpose

Preserve terminal output, direct command status and channel lifetime across SSH flow control.

## ADDED Requirements

### Requirement: Final terminal bytes precede exit status under flow control

For a connected client that resumes consuming, a PTY channel SHALL deliver all terminal output queued at direct command exit, once and in order, before exit status and channel close. An idle descendant holding the slave SHALL retain the existing bounded drain behavior.

#### Scenario: Slow reader resumes

- **WHEN** the direct shell has exited with status 23 and the SSH writer waits longer than the existing one-second drain interval for window credit
- **THEN** once credit resumes the client receives the full expected byte sequence followed by status 23 and channel completion

#### Scenario: Idle slave holder

- **WHEN** the direct shell exits normally after its marker is delivered and an idle descendant keeps the slave open
- **THEN** the client receives the direct status within the existing bounded drain interval plus scheduling tolerance

#### Scenario: Channel closes during delivery

- **WHEN** a client closes a channel whose final bytes await credit
- **THEN** its read and write relays terminate within the existing cleanup bound, and a sibling channel remains usable
