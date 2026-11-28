## Purpose

Reject incompatible kernels and provision enough guest capacity before accepting SSH clients.

## ADDED Requirements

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
