## ADDED Requirements

### Requirement: A warm cache permits read-only reuse of the canonical host key

When a complete cached image and valid canonical host key are readable and the reserved pending name is absent, the service SHALL use the existing validated identity without requiring or attempting a cache write.

#### Scenario: First start with a provisioned identity

- **WHEN** an unprivileged service starts with a private read-only cache, a mode-0400 valid key, and no lock or pending file
- **THEN** a guest accepts a login pinned to the preprovisioned public fingerprint and the cache gains no entries

#### Scenario: Existing lock on read-only storage

- **WHEN** the same warm cache already contains a private lock from an earlier run
- **THEN** the service starts without opening it for writing and a restart presents the same fingerprint

#### Scenario: Recovery needs a write

- **WHEN** a candidate requires recovery in read-only storage or the canonical key is absent
- **THEN** startup fails with the relevant filesystem or recovery cause and preserves the entries for a later writable start

#### Scenario: Unexpected or unreadable entries

- **WHEN** an identity is invalid or insecure, a reserved pending entry is unexpected, or pending absence cannot be established
- **THEN** startup reports the failure and preserves the canonical identity and unrelated entries
