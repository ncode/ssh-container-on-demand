## Purpose

Verify native guest allocation, teardown and safe cleanup of the test’s own resources on supported hosts.

## ADDED Requirements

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
