## Purpose

Reject incompatible kernels and provision enough guest capacity before accepting SSH clients.

## ADDED Requirements

### Requirement: PVH preflight checks every file-backed load segment

For a Linux x86-64 guest, the service SHALL reject a kernel whose ELF loadable file extent exceeds the opened file, overflows the supported range or declares more file data than memory. Validation SHALL finish before OCI resolution or listener creation.

#### Scenario: Readable entry in a truncated segment

- **WHEN** the entry byte exists but only 16 bytes of a declared 4,096-byte load segment are present
- **THEN** startup reports the kernel setting and invalid PVH load extent before registry or listener activity

#### Scenario: Truncated segment after a valid entry

- **WHEN** the entry maps to a complete segment and another loadable segment extends one byte past EOF
- **THEN** the kernel is rejected independent of program-header order

#### Scenario: Valid ELF boundaries

- **WHEN** the final file-backed segment ends exactly at EOF and the kernel also has a valid memory-only segment
- **THEN** preflight accepts the otherwise valid kernel and requires the PVH entry itself to lie in file-backed data

#### Scenario: Arithmetic boundary

- **WHEN** a declared file extent cannot be represented safely or its file size exceeds its memory size
- **THEN** preflight rejects the input with a kernel-path diagnostic
