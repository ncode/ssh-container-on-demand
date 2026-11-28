## Purpose

Preserve supported image identities and provision an ext4 layout that can represent the flattened guest root.

## ADDED Requirements

### Requirement: Ext4 admission enforces the symlink storage limit

Disk-backed admission SHALL validate each final symlink target in bytes including its terminating NUL against the selected ext4 block size before opening the listener.

#### Scenario: Small-block boundary

- **WHEN** a 160 MiB layout uses 1,024-byte blocks and otherwise valid symlinks have targets of 1,023 and 1,024 bytes in separate fixtures
- **THEN** the first fixture fits and the second fails with the affected entry, required bytes and ext4 limit

#### Scenario: Different layout

- **WHEN** an otherwise valid 1,104-byte target is checked against 1 KiB and 4 KiB ext4 block sizes
- **THEN** the small-block layout fails during admission and the larger one can extract the link intact

### Requirement: Ext4 admission enforces final names per inode

Disk-backed admission SHALL count the data-bearing name and every surviving alias for each shared file inode in the final archive. It SHALL reject counts above 65,000 before listening.

#### Scenario: Exact fit and one over

- **WHEN** two otherwise sufficient layouts contain 65,000 and 65,001 names respectively for one file inode
- **THEN** the first passes link-count admission and the second identifies the inode’s representative name, count and limit

#### Scenario: Aliases after layer changes

- **WHEN** some aliases occur before their payload in the tar and earlier layer names were removed or replaced
- **THEN** the count follows the surviving inode identities and does not combine unrelated files
