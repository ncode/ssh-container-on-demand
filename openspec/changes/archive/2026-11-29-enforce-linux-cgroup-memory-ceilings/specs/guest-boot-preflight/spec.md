## Purpose

Reject incompatible kernels and provision enough RAM-backed filesystem capacity before accepting SSH clients.

## ADDED Requirements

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
