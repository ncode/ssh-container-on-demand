## ADDED Requirements

### Requirement: Host admission validates final numeric ownership

The host SHALL reject final inode owners outside the guest-supported range from zero through 4294967294 before accepting connections in either storage mode and before publishing a new archive.

#### Scenario: Invalid owner in either path

- **WHEN** a surviving file has a negative ID or reserved UID or GID 4294967295 on cold export or cached admission
- **THEN** preparation fails with the affected pathname and an ownership diagnostic

#### Scenario: Valid final filesystem

- **WHEN** invalid ownership is removed by a later layer or surviving owners are at either supported boundary
- **THEN** ownership validation permits the final filesystem
