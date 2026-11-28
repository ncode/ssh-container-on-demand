## Purpose

Use verified Linux memory-controller data to determine how much guest memory the serving process and a newly launched worker can allocate.

## ADDED Requirements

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
