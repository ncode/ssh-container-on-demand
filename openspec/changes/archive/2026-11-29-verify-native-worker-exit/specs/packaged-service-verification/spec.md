## Purpose

Verify that the distributed executable can prepare and serve the guest embedded in that exact build.

## ADDED Requirements

### Requirement: Native crash verification observes guest termination

The packaged acceptance check SHALL observe each affected worker and its native VM owner independently of filesystem cleanup, and SHALL require termination and private-state removal within one teardown deadline.

#### Scenario: Parent loss during boot and relay

- **WHEN** the serving process exits abruptly after native allocation during boot, or during an authenticated relay
- **THEN** the check confirms exit of the recorded worker and release of that specific VM within five seconds of parent termination, along with removal of its private state

#### Scenario: Directory removed while owner is live

- **WHEN** a controlled teardown fixture removes its directory while the recorded native owner still holds the resource
- **THEN** the verifier reports the live owner as outstanding and fails when its deadline expires

#### Scenario: Independent service survives

- **WHEN** an affected guest is verified alongside another server sharing the stable key cache
- **THEN** the independent session remains operational and a new connection to its server authenticates with the pinned key

#### Scenario: Early assertion failure

- **WHEN** connection setup or authentication fails after a worker has started and before a guest hostname is available
- **THEN** the harness still checks and cleans the test-owned worker, backend and private state within bounded teardown
