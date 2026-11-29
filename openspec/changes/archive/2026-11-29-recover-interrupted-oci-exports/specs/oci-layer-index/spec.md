## Purpose

Publish complete flattened OCI images atomically and recover storage used by interrupted cache preparation.

## ADDED Requirements

### Requirement: Interrupted OCI export staging is recoverable

On a subsequent writable cache preparation the service SHALL reclaim abandoned partial archives created by this staging protocol, including work for another digest. Active publishers, published archives and unrelated files SHALL be preserved.

#### Scenario: Interrupted before publication

- **WHEN** a cold exporter terminates during a payload write or after finishing the archive and before publication
- **THEN** a later writable preparation reclaims its abandoned staging bytes and readers can open only complete canonical archives

#### Scenario: Different digest and concurrent work

- **WHEN** a preparation starts for another digest while one staged export is abandoned and a second exporter is still writing
- **THEN** recovery reclaims the abandoned export while the active export can finish with its expected archive

#### Scenario: Interruption after publication

- **WHEN** the publisher dies after a complete canonical name becomes visible but before removing temporary state
- **THEN** recovery removes only its staging reference and a reader holding the published archive finishes successfully

#### Scenario: Legacy artifacts and read-only hits

- **WHEN** a complete image is opened from a read-only cache containing older or unrelated temporary entries
- **THEN** the warm read succeeds and the entries are preserved for separately identified offline maintenance
