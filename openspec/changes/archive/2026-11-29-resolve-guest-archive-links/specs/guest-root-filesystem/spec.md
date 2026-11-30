## ADDED Requirements

### Requirement: Representable symlink targets

Cold and warm admission SHALL reject an empty symlink target before listening and identify the offending name.

#### Scenario: A final symlink has zero bytes of target text

- **WHEN** a final symlink has zero bytes of target text
- **THEN** rAM and ext4 preparation both fail before accepting a connection.

### Requirement: Bounded hard-link materialization

The guest SHALL materialize forward and chained hard links with linear dependency work and preserve the target inode.

#### Scenario: A warm archive contains a reverse-ordered chain and multiple aliases of its final member

- **WHEN** a warm archive contains a reverse-ordered chain and multiple aliases of its final member
- **THEN** every alias resolves to the original inode with bounded work per record. Missing targets and cycles return an extraction error.
