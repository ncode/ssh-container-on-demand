## Purpose

Release connection-owned guest resources when a client disconnects during relay, while keeping active transports usable through idle periods and temporary stalls.

## ADDED Requirements

### Requirement: An observable client disconnect ends a blocked relay

On both supported host platforms, the service SHALL tear down a ready guest within five seconds of a peer end-of-stream or reset becoming observable on its accepted TCP socket during a blocked relay. Cleanup SHALL reap its worker, release the native guest, remove its private state and make the slot reusable independently of further guest I/O.

#### Scenario: Orderly close during a blocked guest write

- **GIVEN** the server is at capacity, a ready guest has stopped reading and the reverse relay is waiting for guest output
- **WHEN** the host receives the affected client's TCP end-of-stream while the forward write is blocked
- **THEN** within five seconds the affected worker has exited, its native allocation and private state are gone, and the server can admit a replacement
- **AND** an authenticated client in a separate occupied slot can still execute a command

#### Scenario: Reset with client bytes still queued

- **WHEN** the host observes a TCP reset with unread input queued and the guest still cannot accept more data
- **THEN** cleanup meets the same five-second bound without waiting for a successful read or write by the guest

#### Scenario: A live transport stalls and resumes

- **WHEN** a connected client is idle, or the guest stops reading for longer than five seconds and then resumes while the client remains connected
- **THEN** the same guest remains usable, and the relay delivers pending bytes exactly once in order, including any bytes accepted during boot
