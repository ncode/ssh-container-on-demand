## ADDED Requirements

### Requirement: KVM API preflight

Linux startup SHALL verify the supported KVM API version on the opened descriptor before OCI resolution.

#### Scenario: An accessible regular file is substituted for the KVM descriptor

- **WHEN** an accessible regular file is substituted for the KVM descriptor
- **THEN** preflight returns an actionable KVM error before binding a listener.

### Requirement: x86 kernel entry and note selection

Kernel validation SHALL reject an ELF entry below 1 MiB and require a valid file-backed physical entry in the note segment selected by the native loader.

#### Scenario: A low ELF entry or a later PT_NOTE without a PVH entry would prevent native boot

- **WHEN** a low ELF entry or a later PT_NOTE without a PVH entry would prevent native boot
- **THEN** preflight rejects the kernel. A correctly loaded kernel with a final valid PVH note passes.
