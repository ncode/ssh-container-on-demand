## ADDED Requirements

### Requirement: Startup cancellation interrupts host-key coordination

A service waiting to create or recover its SSH identity SHALL honor startup cancellation while the publisher still holds its lock. A cancelled waiter SHALL preserve the publisher’s files and the stable identity.

#### Scenario: Cold or pending identity

- **WHEN** startup is cancelled during lock contention with an absent canonical key or a pending publication
- **THEN** the waiter exits promptly with a cancellation cause before listener startup and the holder can finish with the same identity

#### Scenario: Contention clears normally

- **WHEN** the active publisher finishes while another uncancelled startup is waiting
- **THEN** both use the winning canonical key and its fingerprint

#### Scenario: Read-only warm reuse

- **WHEN** a valid canonical key exists in a read-only cache and no pending publication requires recovery
- **THEN** startup reuses it without requiring a writable lock
