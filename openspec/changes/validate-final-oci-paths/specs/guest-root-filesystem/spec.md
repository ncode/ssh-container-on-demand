## Purpose

Admit final OCI filesystem trees that can be represented safely by the selected guest storage mode.

## ADDED Requirements

### Requirement: Admission checks final filesystem name and target lengths

Before listening, both storage modes SHALL reject any final pathname component over 255 bytes, including implicit directory components. RAM mode SHALL reject a symlink target of 4096 bytes or more. Ext4 SHALL also enforce its existing per-block symlink limit.

#### Scenario: Component boundary

- **WHEN** an otherwise representable final file, alias or implicit parent has a 255-byte component or a 256-byte component
- **THEN** the 255-byte case can be extracted and the 256-byte case fails preflight with the path and applicable byte limit on cold and warm admission

#### Scenario: Target boundary

- **WHEN** a RAM symlink target is 4095 or 4096 bytes long
- **THEN** the former can be created and read back and the latter fails before listening
- **AND** ext4 retains the stricter limit when its block geometry requires one

### Requirement: Relative symlink policy applies at every surviving name

The service SHALL validate each final relative symlink target from the parent of every surviving name for its inode, including hard-link aliases. Admission SHALL enforce the rule for newly flattened and previously cached archives.

#### Scenario: Shallower alias

- **WHEN** a target is within the guest root from the original symlink location but would traverse above it from a surviving alias
- **THEN** the final image fails preparation or warm admission before listening with the offending alias identified

#### Scenario: Layer replacement and safe aliases

- **WHEN** an alias is removed by a later layer or survives at a depth from which the target stays within the guest root
- **THEN** only surviving names determine this final alias check and otherwise valid images preserve the target text and hard-link identity
