# guest-root-filesystem Specification

## Purpose
Preserve the Linux image’s file contents, identities and safe metadata when constructing a private guest root that has enough capacity to unpack it.

## Requirements

### Requirement: Image ownership and permissions

Before SSH accepts logins, the service SHALL restore numeric UID and GID for extracted inodes, ordinary permission bits and directory sticky bits in both storage modes. It SHALL clear setuid and setgid bits and keep the root filesystem mounted nosuid and nodev. The root mount and the explicitly provisioned account files and home follow the bootstrap’s ownership rules.

#### Scenario: System and user files

- **WHEN** a fixture contains a root-owned executable with mode 0755, a data file owned by UID 123 and GID 456, and a temporary directory with mode 1777
- **THEN** their owners and safe modes match the fixture, the login user cannot write the system executable, and the configured home is writable

#### Scenario: Confinement during metadata restore

- **WHEN** an archive contains a symbolic link with its own numeric owner
- **THEN** the link receives its metadata without changing the target’s owner or permissions, and all archive writes stay within the private guest root

### Requirement: Hard links survive layer changes

A flattened archive SHALL represent the final filesystem produced by applying the OCI layers in order. Removing or replacing one name of a hard-linked file SHALL preserve the data and metadata of surviving names. Names that still share one file SHALL refer to one inode after unpacking.

#### Scenario: Deletion in an upper layer

- **WHEN** a lower layer contains a file and two hard links to it and an upper layer deletes the original name
- **THEN** the original is absent, both surviving names share an inode and return the original contents and owner

#### Scenario: Replacement in an upper layer

- **WHEN** an upper layer removes a file and supplies new contents at the same name while a lower-layer alias survives
- **THEN** the replaced name has the new contents and the alias retains the old contents

#### Scenario: Cache from a previous release

- **WHEN** an old flattened archive exists for the selected image digest
- **THEN** the corrected result is prepared or selected before use, including its sizing information, and a concurrent reader sees a complete archive

### Requirement: File-aware ext4 capacity

For disk-backed guests the service SHALL account for distinct inodes, data blocks and filesystem overhead as well as the existing size limits. An accepted disk layout SHALL accommodate extraction and account provisioning. An insufficient configured disk SHALL produce a capacity diagnostic before the listener accepts clients.

#### Scenario: Many small files

- **WHEN** the image contains more than 20,480 distinct small files and a 160 MiB layout has enough bytes and can supply the necessary inodes
- **THEN** formatting provisions sufficient inodes and space for the image and the guest can complete initialization

#### Scenario: Insufficient layout

- **WHEN** the configured disk cannot accommodate the final image and required filesystem metadata
- **THEN** startup identifies the disk setting and reports the required capacity or constraint

#### Scenario: RAM-backed root

- **WHEN** the configured disk size is zero
- **THEN** the service uses RAM-backed sizing and the same image ownership and hard-link semantics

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

### Requirement: Ext4 preflight releases probe blocks on process exit

The capacity probe SHALL release its allocated storage when the formatter process exits, including abrupt termination during or after formatting. Probe cleanup SHALL preserve concurrent probes and private worker disks.

#### Scenario: Interruption after allocation

- **WHEN** the startup process exits abruptly while an ext4 probe has allocated metadata blocks
- **THEN** the probe’s blocks are reclaimable on process exit without a service restart and no populated named probe remains

#### Scenario: Successful or failed formatting

- **WHEN** preflight completes or returns a formatting or capacity error
- **THEN** all probe handles are closed, the original result is preserved and a subsequent admission can run

#### Scenario: Concurrent probes

- **WHEN** one startup exits while another still verifies its own geometry
- **THEN** the surviving probe completes and its measured capacity remains correct

### Requirement: Validated image identity through launch

Each service generation SHALL size, validate and attach the same opened read-only OCI archive in both storage modes.

#### Scenario: The archive pathname is replaced or removed after startup but before new guest connections

- **WHEN** the archive pathname is replaced or removed after startup but before new guest connections
- **THEN** new guests of the live generation can read the originally validated image, while a fresh startup selects and validates its own archive.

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

### Requirement: Large directory fanout on ext4

An ext4 root that passes capacity planning SHALL allow extraction of more than 64,998 immediate subdirectories when the image fits its inode and block budgets.

#### Scenario: A sufficiently sized OCI image contains 64,999 immediate subdirectories under one parent

- **WHEN** a sufficiently sized OCI image contains 64,999 immediate subdirectories under one parent
- **THEN** the packaged guest reaches authenticated command execution and the first and last child directories exist.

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

### Requirement: Host admission validates final numeric ownership

The host SHALL reject final inode owners outside the guest-supported range from zero through 4294967294 before accepting connections in either storage mode and before publishing a new archive.

#### Scenario: Invalid owner in either path

- **WHEN** a surviving file has a negative ID or reserved UID or GID 4294967295 on cold export or cached admission
- **THEN** preparation fails with the affected pathname and an ownership diagnostic

#### Scenario: Valid final filesystem

- **WHEN** invalid ownership is removed by a later layer or surviving owners are at either supported boundary
- **THEN** ownership validation permits the final filesystem

### Requirement: Regular files and directories retain image modification times

The guest SHALL restore archived modification times for regular files and explicitly archived directories in both storage modes, including the shared inode of a hard-linked file.

#### Scenario: Timestamp-dependent files

- **WHEN** a source file and its generated target carry distinct image modification times
- **THEN** their original chronological order and filesystem-supported precision are preserved

#### Scenario: Directory and hard link

- **WHEN** a directory has children and two paths refer to the same regular inode
- **THEN** the directory retains its image time and both file names report the data-bearing entry’s time

### Requirement: Ext4 preflight uses the worker storage directory

The startup formatter SHALL allocate its anonymous probe under the same parent directory used to create worker state, independently of the process temporary directory.

#### Scenario: Different temporary directory

- **WHEN** the process temporary directory points elsewhere
- **THEN** both private worker state and the unlinked format probe use the worker storage parent

#### Scenario: Probe lifetime

- **WHEN** formatting succeeds, fails or is canceled
- **THEN** the probe has zero names while allocated and releases storage on close
