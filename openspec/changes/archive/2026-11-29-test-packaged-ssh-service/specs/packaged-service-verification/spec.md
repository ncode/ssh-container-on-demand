## Purpose

Verify that the distributed executable can prepare and serve the guest embedded in that exact build.

## ADDED Requirements

### Requirement: The release executable serves the acceptance fixture

The live acceptance check SHALL launch the selected release executable through its public service command with isolated configuration and verify its SSH host identity using a disposable pinned key.

#### Scenario: Complete package

- **WHEN** the check runs a release build with the documented kernel and matching fixture image on a supported host
- **THEN** both ext4 and RAM guests authenticate, satisfy the existing filesystem, terminal, channel and process-reaping assertions, and are reaped on disconnect

#### Scenario: Incomplete package

- **WHEN** the same check runs an otherwise valid executable missing its embedded bootstrap
- **THEN** the check returns failure within its startup deadline, identifies the bootstrap failure, and obtains no successful guest session from that build

### Requirement: The harness owns its runtime state

The live check SHALL limit fixture setup, service startup, SSH operations and teardown, and release its subprocesses, keys and private state on success and failure.

#### Scenario: Interrupted assertion

- **WHEN** an assertion fails after the service begins listening
- **THEN** the test identifies the mode and failed step, terminates the service and its workers, and removes only test-owned state

#### Scenario: Routine test run

- **WHEN** the ordinary unit or race suite runs without virtualization inputs
- **THEN** it completes without a live kernel, credentials or registry
