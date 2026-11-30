## ADDED Requirements

### Requirement: Durable host-key publication

Before returning a newly published identity, the service SHALL flush the candidate and the directory entry using the platform filesystem synchronization operations. Concurrent starts and retries SHALL honor the publication boundary.

#### Scenario: New or recovered candidate

- **WHEN** a valid candidate is created or recovered for publication
- **THEN** the candidate is synchronized before promotion and the directory is synchronized before the identity is used

#### Scenario: Synchronization fails

- **WHEN** a file or directory flush fails
- **THEN** startup reports the cause and a later successful attempt can recover the same valid identity

#### Scenario: Read-only warm identity

- **WHEN** the service opens a fully provisioned private read-only cache
- **THEN** it can reuse the canonical fingerprint without mutating the cache
