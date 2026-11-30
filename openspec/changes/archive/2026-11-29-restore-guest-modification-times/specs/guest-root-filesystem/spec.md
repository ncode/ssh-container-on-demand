## ADDED Requirements

### Requirement: Regular files and directories retain image modification times

The guest SHALL restore archived modification times for regular files and explicitly archived directories in both storage modes, including the shared inode of a hard-linked file.

#### Scenario: Timestamp-dependent files

- **WHEN** a source file and its generated target carry distinct image modification times
- **THEN** their original chronological order and filesystem-supported precision are preserved

#### Scenario: Directory and hard link

- **WHEN** a directory has children and two paths refer to the same regular inode
- **THEN** the directory retains its image time and both file names report the data-bearing entry’s time
