## Purpose

Preserve the Linux image’s file contents, identities and safe metadata when constructing a private guest root that has enough capacity to unpack it.

## ADDED Requirements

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
