## Purpose

Recover verified private resources when a guest worker dies and its serving process survives.

## ADDED Requirements

### Requirement: The surviving server recovers acknowledged worker state

When a worker exits abruptly after its state handoff, the surviving server SHALL reap it and reclaim the verified private state before releasing its admission slot. Native teardown and slot reuse SHALL satisfy the existing five-second target.

#### Scenario: Worker lost after native allocation

- **WHEN** an identified worker with an allocated VM exits abruptly while the server and a sibling guest remain alive
- **THEN** within five seconds the worker and native owner are gone, the original private disk, socket, log and directory are released, and a replacement can be admitted
- **AND** the sibling executes its next command and shared image and identity data remain usable

#### Scenario: Directory name reused

- **WHEN** the former state path names a different directory before fallback cleanup
- **THEN** the replacement and its contents survive, and fallback acts only on state proven to belong to the reaped worker

#### Scenario: Ordinary exit or incomplete handoff

- **WHEN** the worker has already cleaned up, or the parent lacks a verified state reference
- **THEN** normal teardown is idempotent and the parent never recursively removes an unverified pathname
