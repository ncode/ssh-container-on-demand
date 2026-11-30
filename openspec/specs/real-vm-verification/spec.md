# real-vm-verification Specification

## Purpose
Provide a repeatable hardware-backed check for guest behavior that a host-side worker substitute cannot exercise.

## Requirements

### Requirement: Explicit hardware-backed test run

An opt-in test SHALL exercise the signed host, real worker, Linux bootstrap and authenticated SSH connection on a supported Mac, once with ext4 and once with a RAM-backed root. Ordinary unit and race tests SHALL run without a kernel, VM or live registry.

#### Scenario: Explicit invocation

- **WHEN** a developer supplies the documented compatible kernel and fixture image and selects the live test
- **THEN** both storage modes boot, verify the expected host key and authenticate using disposable credentials

#### Scenario: Missing prerequisites

- **WHEN** the developer explicitly requests the live check with a required input missing
- **THEN** the invocation reports the missing prerequisite and returns an unsuccessful status

### Requirement: Assertions inside each real guest

The test SHALL check file ownership and modes, nested terminal I/O, channel-scoped foreground cleanup and PID 1 orphan reaping in each storage mode. An assertion failure SHALL identify the storage mode and behavior.

#### Scenario: Verify the image and terminal

- **WHEN** the client logs in and requests a terminal
- **THEN** the login identity and home, root-owned executable, sticky directory and I/O on a second allocated terminal all match the fixture expectations

#### Scenario: Verify session cleanup

- **WHEN** two channels share one connection and one closes with a foreground command running
- **THEN** its process is gone, the sibling can run a command and a separately adopted and exited child is eventually reaped

### Requirement: Bounded test cleanup

The live test SHALL bound boot, SSH operations and cleanup, and release its own resources after success or failure.

#### Scenario: A live assertion fails

- **WHEN** an assertion interrupts a test after the real guest has started
- **THEN** the client and worker exit and the harness cleans up its temporary state and keys while preserving other running services
