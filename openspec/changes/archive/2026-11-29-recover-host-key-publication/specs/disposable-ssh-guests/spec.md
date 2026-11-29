## ADDED Requirements

### Requirement: Cold host-key publication is recoverable

First initialization SHALL publish exactly one service-created name for the active private host key. Concurrent starts, process interruption and subsequent rotation SHALL preserve the operator’s canonical identity and keep private bytes out of diagnostics.

#### Scenario: Interrupted before publication

- **WHEN** the first initializer exits while writing a candidate or after completing it but before publication
- **THEN** no partial canonical key is visible and the next start recovers or replaces the unpublished candidate and publishes one valid private key

#### Scenario: Interrupted immediately after publication

- **WHEN** the first initializer terminates immediately after the canonical name becomes visible
- **THEN** the key is complete and private, its pending name is absent immediately, and the next service presents the same fingerprint

#### Scenario: Concurrent cold starts

- **WHEN** two servers initialize the same empty cache concurrently and one is interrupted at a publication boundary
- **THEN** each successful server uses the same canonical identity and recovery preserves that identity

#### Scenario: Existing key and operator rotation

- **WHEN** a valid canonical key exists or the operator replaces it while servers using the old key are stopped
- **THEN** a fresh server uses the existing or replacement key and stale pending state cannot supersede it

#### Scenario: Unexpected cache entry

- **WHEN** a canonical file is malformed, has insecure permissions, or a pending path is an unexpected link or file type during recovery
- **THEN** the service fails safely with a diagnostic and preserves unrelated files and any existing canonical identity
