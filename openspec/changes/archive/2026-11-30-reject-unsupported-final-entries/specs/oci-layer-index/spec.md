## ADDED Requirements

### Requirement: Final archive types are checked before publication

Image export SHALL reject surviving entry types that the guest cannot extract before writing or publishing a flattened archive. Earlier unsupported entries removed or replaced by later layers SHALL be permitted.

#### Scenario: Surviving unsupported node

- **WHEN** the final tree contains a FIFO or device node
- **THEN** preparation fails with the path and type and leaves no published or staging file

#### Scenario: Replaced unsupported node

- **WHEN** a later layer removes or replaces the last unsupported name with supported contents
- **THEN** the flattened archive can be prepared

#### Scenario: Previously cached node

- **WHEN** an existing archive contains an unsupported node
- **THEN** admission rejects the archive in either storage mode
