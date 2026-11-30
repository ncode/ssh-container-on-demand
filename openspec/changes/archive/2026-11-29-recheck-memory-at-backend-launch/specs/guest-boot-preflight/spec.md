## Purpose

Apply verified Linux memory ceilings at each guest admission and at the point of native launch.

## ADDED Requirements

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
