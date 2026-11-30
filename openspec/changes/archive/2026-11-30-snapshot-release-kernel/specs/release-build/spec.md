## ADDED Requirements

### Requirement: Release acceptance boots the checksum-verified kernel snapshot

The release target SHALL take a private copy of the selected kernel, verify the checksum of that copy before building, and pass the same snapshot to the native acceptance harness.

#### Scenario: Replacement during build

- **WHEN** the source pathname is atomically replaced after verification
- **THEN** the harness reads the original verified bytes from a private snapshot

#### Scenario: Fixture mismatch

- **WHEN** the copy does not match the expected digest
- **THEN** the target fails before building and removes the snapshot

#### Scenario: Test process failure

- **WHEN** the nested acceptance target fails
- **THEN** the release target returns failure and cleans its private copy
