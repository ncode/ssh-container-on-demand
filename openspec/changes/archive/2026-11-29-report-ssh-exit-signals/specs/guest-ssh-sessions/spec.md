## ADDED Requirements

### Requirement: SSH clients receive direct termination signals

The guest SHALL report a direct child terminated by a signal through SSH exit-signal after pending command output, preserving stderr and the core-dump indication. Normal exits SHALL retain their numeric status.

#### Scenario: Signaled command

- **WHEN** a direct command terminates with SIGTERM on a pipe or PTY channel
- **THEN** the client receives TERM and the command's final output without a server-generated stderr line

#### Scenario: Numeric failure

- **WHEN** a command exits normally with status one
- **THEN** the client receives exit-status one and no exit-signal
