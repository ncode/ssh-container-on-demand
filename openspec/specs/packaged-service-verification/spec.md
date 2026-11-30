# packaged-service-verification Specification

## Purpose
Verify that the distributed executable can prepare and serve the guest embedded in that exact build.

## Requirements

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

### Requirement: The boot interruption occurs after observable native allocation

The packaged crash test SHALL establish native allocation for the specific guest and keep SSH readiness pending before interrupting the server. It SHALL require exit of the worker and native owner and disappearance of state within the existing five-second deadline.

#### Scenario: Executable exists before allocation

- **WHEN** the Linux backend process has started but VM allocation has not happened
- **THEN** the test waits and fails on its observation deadline if allocation evidence never appears

#### Scenario: VM allocated before SSH

- **WHEN** a Linux KVM or Apple silicon fixture owns a native VM and a controlled readiness gate is closed
- **THEN** the test records guest-specific evidence and interrupts the server while the VM is live and before a login can succeed

### Requirement: Harness cleanup preserves the original teardown failure

If a lifecycle assertion fails, the harness SHALL record the original failure and perform bounded recovery for positively identified test-owned resources. An identity mismatch SHALL prevent signaling or deleting a replacement.

#### Scenario: Surviving owner

- **WHEN** the state pathname disappears while a recorded test-owned process holds the resource beyond the assertion deadline
- **THEN** the assertion fails and fallback cleanup terminates the verified survivor and reaps any direct child owned by the harness

#### Scenario: Interrupted setup

- **WHEN** an assertion aborts before authentication or after only part of the guest’s ownership information was captured
- **THEN** registered cleanup releases the connection and all positively identified resources and reports any owner it cannot verify

#### Scenario: Reused PID or replaced directory

- **WHEN** an observed PID or path now refers to a different process or directory
- **THEN** cleanup preserves the replacement and verifies the independent service with a fresh pinned login

### Requirement: Packaged tests demonstrate writable-root isolation across two live transports

Packaged acceptance SHALL verify the canonical one-guest-per-connection isolation scenario in ext4 and RAM modes using two independent authenticated transports to the same service and account.

#### Scenario: Sharing and isolation

- **WHEN** connection A writes a unique marker to its writable home while connection B remains authenticated
- **THEN** a new channel on A reads its exact contents and a new channel on B confirms that path is absent in its own writable home

#### Scenario: Independent writes and teardown

- **WHEN** B writes its own content at the same relative path while A remains connected
- **THEN** A and B each read the exact contents they wrote
- **AND** after A disconnects, a new channel on B can still read B’s contents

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

### Requirement: Acceptance fixtures use configured registry credentials

The acceptance harness SHALL resolve its base image with the service's registry keychain and Linux host architecture selection, including digest-pinned images in private registries.

#### Scenario: Private fixture

- **WHEN** the maintainer supplies valid registry credentials and a digest-pinned image for the host architecture
- **THEN** the harness retrieves the image and can build the local test fixture

#### Scenario: Unavailable credentials

- **WHEN** credentials required for the base image are missing
- **THEN** the harness reports an image resolution error and the private fixture stays inaccessible
