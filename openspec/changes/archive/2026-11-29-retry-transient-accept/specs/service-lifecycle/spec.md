## ADDED Requirements

### Requirement: Temporary listener failure preserves active guests

The server SHALL keep admitted guests alive during recoverable accept failures, back off between retries, resume admission after recovery, and interrupt retries when the service stops.

#### Scenario: Transient exhaustion

- **WHEN** an active worker exists and accepting another client temporarily exhausts file descriptors
- **THEN** the worker keeps its state and the listener admits another connection after recovery

#### Scenario: Terminal failure and shutdown

- **WHEN** the listener returns a permanent error or the service is cancelled during retry
- **THEN** the server returns the permanent cause or completes normal shutdown and reaps its workers
