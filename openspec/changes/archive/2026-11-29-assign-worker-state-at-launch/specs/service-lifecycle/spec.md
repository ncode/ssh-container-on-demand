## Purpose

Release per-connection resources from worker launch onward, including loss of the serving process during handoff.

## ADDED Requirements

### Requirement: Connection state has a live cleanup owner from creation

Every named per-connection directory, serial log, socket and disk SHALL have an owner capable of cleanup on parent loss from the moment the name is created. Parent loss during launch SHALL release owned resources within five seconds without a restart.

#### Scenario: Parent loss before the worker exists

- **WHEN** the parent exits after accepting a connection but before the worker starts
- **THEN** the attempt leaves no named connection state or native VM

#### Scenario: Parent loss during handoff

- **WHEN** the worker has created private state but the parent has not received its startup information when the parent exits
- **THEN** the worker exits and removes its own state within five seconds while an independent guest remains usable

#### Scenario: Failure and client cancellation

- **WHEN** worker creation fails, handoff is incomplete, or the client disconnects before relay
- **THEN** the live server releases the slot and reports the available cause while the next admitted connection can use the slot

#### Scenario: Ready guest

- **WHEN** startup completes and later the client disconnects or the server shuts down
- **THEN** the normal relay, bounded diagnostic reporting and cleanup of the affected guest continue to work
