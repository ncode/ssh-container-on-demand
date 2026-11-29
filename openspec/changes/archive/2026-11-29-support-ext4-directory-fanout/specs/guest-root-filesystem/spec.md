## ADDED Requirements

### Requirement: Large directory fanout on ext4

An ext4 root that passes capacity planning SHALL allow extraction of more than 64,998 immediate subdirectories when the image fits its inode and block budgets.

#### Scenario: A sufficiently sized OCI image contains 64,999 immediate subdirectories under one parent

- **WHEN** a sufficiently sized OCI image contains 64,999 immediate subdirectories under one parent
- **THEN** the packaged guest reaches authenticated command execution and the first and last child directories exist.
