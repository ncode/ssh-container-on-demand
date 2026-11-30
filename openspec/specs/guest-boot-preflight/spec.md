# guest-boot-preflight Specification

## Purpose
Reject incompatible kernels and provision enough RAM-backed filesystem capacity before accepting SSH clients.

## Requirements

### Requirement: Linux guest memory respects effective hard limits

The service SHALL cap guest memory at the smaller of physical memory and the tightest discoverable applicable cgroup hard limit, rounding down to whole MiB. This ceiling SHALL apply to automatic and explicit RAM in both storage modes.

#### Scenario: Inherited finite limit

- **WHEN** a process runs in a child cgroup with an unlimited or looser local limit and a tighter visible ancestor limit
- **THEN** an allocation above the ancestor limit fails before the listener opens and identifies the relevant setting, allocation, effective ceiling and limit source

#### Scenario: Exact fit and rounding

- **WHEN** an otherwise valid allocation equals the whole-MiB effective ceiling, or exceeds it by one MiB
- **THEN** the exact fit is admitted and the larger allocation is rejected

#### Scenario: Unlimited or absent controller

- **WHEN** every applicable hard limit is unlimited, or no memory controller governs the process
- **THEN** admission uses the physical-memory ceiling and ordinary platform resource checks

#### Scenario: Applicable limit is unreadable or malformed

- **WHEN** membership identifies an active memory controller but an applicable hard limit cannot be determined due to a read or format error
- **THEN** startup fails with a capacity-discovery error before accepting clients

#### Scenario: Ceiling changes after startup

- **WHEN** a lower effective limit applies to a worker at launch and the previously resolved guest exceeds it
- **THEN** the worker reports the capacity failure before starting the hypervisor and the service releases the connection slot

### Requirement: Admission uses the exact cgroup pathname

Linux admission SHALL preserve meaningful pathname bytes in process membership and mount metadata and apply the tightest visible hard memory limit belonging to that process and its governing ancestors.

#### Scenario: Distinct sibling names

- **WHEN** the process belongs to a group whose name ends in a space with a 512 MiB limit and a sibling without that space allows 8 GiB
- **THEN** startup rejects a 513 MiB guest with a 512 MiB ceiling and accepts an otherwise valid exact fit

#### Scenario: Worker revalidation

- **WHEN** the verified ancestor ceiling falls below the previously admitted allocation after startup
- **THEN** the worker rejects the allocation before native VM launch and the service releases the slot

### Requirement: Admission disambiguates mounted views of the memory hierarchy

The service SHALL resolve membership using the controller that governs memory and evidence linking the mounted subtree to the calling process. If the active limit cannot be established, admission SHALL report a capacity-discovery failure.

#### Scenario: Unrelated bind mount

- **WHEN** the process is in a 4 GiB hierarchy and a separate bind mount contains the same relative pathname under a 32 MiB limit
- **THEN** the unrelated mount contributes no ceiling in either mount-table order

#### Scenario: Delegated mount

- **WHEN** the only accessible view uses a non-root mount and namespace-relative membership
- **THEN** the service uses the confirmed local group and all applicable visible ancestor limits

#### Scenario: Indeterminate membership

- **WHEN** multiple plausible relative views disagree and the service cannot establish which one governs its process
- **THEN** the service returns a discovery diagnostic before listening or launching a worker

### Requirement: ARM64 preflight requires kernel payload

ARM64 startup SHALL reject an Image consisting solely of its header, including one bearing valid magic. Validation SHALL precede image preparation and listener creation while accepting supported modern and legacy bootable Images.

#### Scenario: Header only

- **WHEN** an otherwise correctly identified 64-byte ARM64 header is the entire file
- **THEN** startup reports the kernel setting and missing payload, performs zero registry requests and opens no listener

#### Scenario: Supported kernels

- **WHEN** a bootable current Image or supported legacy Image with a zero size field is configured
- **THEN** preflight accepts it and a packaged guest can boot with the applicable page-size policy

### Requirement: Workers boot the kernel selected at service startup

Each service generation SHALL bind validation, page-size inspection and native boot to the same selected artifact across atomic replacement or unlink of its configured name. Restart SHALL select and validate the artifact currently configured.

#### Scenario: Path replaced after startup

- **WHEN** the configured kernel is atomically replaced after validation and before two workers launch
- **THEN** both workers boot the originally selected kernel with its corresponding page-size assumptions

#### Scenario: Path removed and service restarted

- **WHEN** the configured name is removed while the service is running
- **THEN** existing service admissions can still boot the selected kernel and a fresh startup reports the missing configuration input

#### Scenario: Invalid replacement

- **WHEN** a fresh service starts against an incompatible replacement
- **THEN** it rejects the replacement before registry or listener activity under the existing architecture-specific checks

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

### Requirement: Bounded public key acquisition

Startup SHALL promptly reject nonregular and oversized public-key inputs while accepting a valid supported regular file.

#### Scenario: The key path is a FIFO with no writer

- **WHEN** the key path is a FIFO with no writer
- **THEN** startup returns a public-key configuration error without waiting for a writer.

### Requirement: Cancellable storage admission

Service shutdown SHALL interrupt storage preparation and suppress readiness on canceled startup.

#### Scenario: Cancellation arrives during archive planning or ext4 probe formatting

- **WHEN** cancellation arrives during archive planning or ext4 probe formatting
- **THEN** preflight returns cancellation, releases temporary resources and does not announce a listener.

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

### Requirement: Governing memory limit of the launching task

The final Linux admission check SHALL use the cgroup memory ceiling inherited by the backend from its launching OS thread.

#### Scenario: The launching thread has a lower v1 limit than its thread-group leader

- **WHEN** the launching thread has a lower v1 limit than its thread-group leader
- **THEN** the worker rejects an excessive allocation before backend launch and accepts an exact fit.

### Requirement: Linux memory admission verifies the mounted source of governing limits

At service startup and immediately before native launch, Linux admission SHALL use only memory-controller data attributable to the caller's governing cgroup and applicable visible ancestors. A covering mount SHALL neither raise nor lower the discovered ceiling. If the active ceiling cannot be established from verified views, capacity discovery SHALL return an error.

#### Scenario: A looser group covers the membership path

- **GIVEN** a governing limit of 512 MiB and a covering group allowing 8 GiB, with an independent verified view exposing the governing limit
- **WHEN** the service evaluates otherwise valid guests of 512 MiB and 513 MiB with sufficient physical memory
- **THEN** it accepts the exact fit and rejects 513 MiB with the governing ceiling in either mount-table order

#### Scenario: A stricter covering mount exposes plausible controller data

- **WHEN** an unrelated mount exposes a 32 MiB limit at a leaf, ancestor or individual limit file and another verified view establishes a 512 MiB governing ceiling
- **THEN** a 512 MiB guest is admissible even when the covering hierarchy has the same controller type and underlying device as the original

#### Scenario: The governing limit cannot be verified

- **WHEN** the only path to a required governing value resolves through an unrelated or unidentifiable mount
- **THEN** service startup reports a Linux memory-capacity discovery error before opening the listener
- **AND** a lower limit, a higher limit, or an unlimited value supplied by that mount cannot authorize a decision

#### Scenario: The worker sees a different mount layout after startup

- **WHEN** startup admitted a configuration and the worker subsequently sees a shadowed limit
- **THEN** the worker rechecks its own view and launches only if the verified governing capacity still covers the request
- **AND** if discovery fails or the verified ceiling is too small, the worker reports the cause and exits before native allocation, the slot is released, and restoring the valid view permits the next connection

### Requirement: Linux workers recheck resolved memory immediately before backend invocation

Linux SHALL evaluate the worker’s resolved guest allocation against its current verified physical and governing cgroup ceiling after private disk preparation and immediately before native launch. Existing early admission SHALL remain in force.

#### Scenario: Ceiling falls during preparation

- **WHEN** a configuration passed early admission but its verified ceiling falls one MiB below the resolved allocation before the backend starts
- **THEN** the worker reports the requested memory and current limiting ceiling, releases state and slot, and never invokes the backend

#### Scenario: Discovery becomes indeterminate

- **WHEN** the worker loses sufficient governing mount evidence at the final check
- **THEN** capacity discovery fails before native launch and restoring a sufficient verified view permits a subsequent guest

#### Scenario: Exact fit

- **WHEN** the final verified ceiling equals the resolved allocation
- **THEN** an otherwise valid worker launches in either RAM or ext4 mode, including when the allocation was sized automatically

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

### Requirement: Aggregate startup memory capacity on Linux

Linux startup SHALL compare the resolved memory per guest multiplied by the configured connection limit with the effective hard memory ceiling before opening the listener. Worker launch SHALL still recheck the allocation of that worker against its current ceiling.

#### Scenario: Individual guests fit but the configured total exceeds the ceiling

- **WHEN** two 768 MiB guests are configured under a 1 GiB visible hard memory limit
- **THEN** startup rejects the configuration and reports the connection limit, per-guest allocation, effective ceiling, limiting source, and maximum connection count

#### Scenario: Configured memory fits exactly

- **WHEN** the sum of all configured guest allocations equals the effective ceiling
- **THEN** the aggregate startup check accepts that configuration

### Requirement: Invalid admission flags fail before preparation

The serve command SHALL reject nonpositive maximum connections and boot timeouts before opening the kernel, probing the backend, resolving an image or preparing guest credentials.

#### Scenario: Invalid options

- **WHEN** serve receives a zero or negative value for either admission flag
- **THEN** the corresponding flag diagnostic appears before any kernel, backend or registry error

#### Scenario: Valid options

- **WHEN** positive values are used with a missing kernel
- **THEN** normal startup reaches kernel validation

### Requirement: Only one bounded private key enters the boot archive

Host-key loading SHALL accept one parseable private key in a file at most 64 KiB long, allow surrounding whitespace, and pass only the validated PEM block to guest preparation.

#### Scenario: Single key

- **WHEN** a valid key has surrounding whitespace
- **THEN** the same signing identity is loaded and only its PEM block enters the guest input

#### Scenario: Unexpected contents

- **WHEN** there is other text, an extra PEM block, or more than 64 KiB
- **THEN** the canonical key is rejected without replacement or logging its contents

#### Scenario: Invalid pending key

- **WHEN** an invalid pending file exists without a canonical key
- **THEN** existing recovery regenerates a valid private candidate
