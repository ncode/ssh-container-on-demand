## Purpose

Reject incompatible kernels and provision enough RAM-backed filesystem capacity before accepting SSH clients.

## ADDED Requirements

### Requirement: Linux x86-64 requires a usable PVH entry

The Linux x86-64 service SHALL verify that its ELF kernel provides a usable physical PVH entry for direct boot before OCI resolution or TCP listener creation.

#### Scenario: Application or malformed note

- **WHEN** the selected file is an x86-64 application, has only unrelated notes, or has a truncated or invalid PVH entry
- **THEN** startup exits with a kernel-path and PVH diagnostic before image access or listener startup

#### Scenario: Compatible kernel

- **WHEN** a supported x86-64 kernel contains a valid PVH entry in its program headers
- **THEN** preflight accepts it even if section names or symbols are absent

#### Scenario: ARM64 host

- **WHEN** a supported ARM64 host selects a compatible uncompressed Linux Image
- **THEN** preflight applies the ARM64 image checks and permits normal startup

### Requirement: RAM admission covers inode and data capacity

For a RAM-backed root, the service SHALL derive finite block and inode capacity from the final filesystem, including page rounding and a reserve for provisioning and a writable home. The resolved VM allocation and guest mount limits SHALL cover that capacity before clients are admitted.

#### Scenario: Dense automatic allocation

- **WHEN** an image with 65,000 distinct empty files plus the guest fixture is selected with automatic memory and sufficient host resources
- **THEN** the guest extracts every file, provisions the account and allows a new file in its home

#### Scenario: Data pages dominate

- **WHEN** many distinct small files require more data pages than their combined tar payload suggests
- **THEN** automatic allocation accommodates the page-rounded data and required guest overhead, or startup reports the host limit before listening

#### Scenario: Insufficient explicit allocation

- **WHEN** the operator sets RAM below the resolved requirement
- **THEN** startup identifies microvm.memory_mib and the limiting capacity before accepting clients

#### Scenario: Archive cache hit and aliases

- **WHEN** multiple names share one inode and the same digest is selected on cold and warm starts
- **THEN** both starts produce the same capacity decision, with directory entries accounted for and shared content counted once
