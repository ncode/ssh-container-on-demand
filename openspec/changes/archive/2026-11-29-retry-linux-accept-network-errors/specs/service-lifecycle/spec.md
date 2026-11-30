## ADDED Requirements

### Requirement: Linux pending TCP errors preserve established sessions

On Linux the service SHALL retry the TCP pending network errors documented by accept(2), keep established guests running, and resume admission after recovery.

#### Scenario: Connection-specific failure

- **WHEN** a connection is already active and a queued connection reports host unreachable
- **THEN** the first connection continues and a later connection can be admitted

#### Scenario: Permanent failure

- **WHEN** the listening descriptor is invalid
- **THEN** serving ends with the underlying error and releases its workers
