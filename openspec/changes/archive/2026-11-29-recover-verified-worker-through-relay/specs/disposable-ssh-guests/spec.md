## ADDED Requirements

### Requirement: Worker exit interrupts active relays

A reaped worker SHALL release its verified state and admission slot within five seconds, including with a blocked client or failed acknowledgement.

#### Scenario: The worker exits while the relay cannot deliver to the client or immediately before acknowledgement

- **WHEN** the worker exits while the relay cannot deliver to the client or immediately before acknowledgement
- **THEN** the surviving server reclaims verified resources, admits another connection and preserves siblings.

### Requirement: Identity-safe state removal

Final cleanup SHALL remove only the captured directory it can verify, including when an empty replacement is installed.

#### Scenario: Another directory occupies the old name during final cleanup

- **WHEN** another directory occupies the old name during final cleanup
- **THEN** the replacement survives and cleanup never recursively modifies its contents.

### Requirement: Owner-scoped handoff acceptance

Pre-spawn verification SHALL attribute observations to the test service.

#### Scenario: An unrelated guest creates state during the pre-spawn check

- **WHEN** an unrelated guest creates state during the pre-spawn check
- **THEN** its activity does not change the result for the observed worker.

### Requirement: Verify relocated test-owned state

Native teardown assertions and fallback recovery SHALL inspect the pinned test-owned directory after process exit, including after relocation.

#### Scenario: A verified directory containing a private disk moves before teardown verification

- **WHEN** its original pathname disappears or identifies a different directory
- **THEN** the harness detects remaining original contents and recovers them through its held directory, preserving the unrelated directory and the original assertion failure.
