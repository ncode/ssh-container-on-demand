## Why

Linux admission currently compares guest RAM against machine-wide physical memory. A service running under a smaller cgroup hard limit can admit a VM that the host will terminate during allocation.

## What Changes

- Resolve the tightest discoverable hard memory ceiling for the Linux service.
- Apply the same ceiling to automatic and explicit allocations, at service startup and worker revalidation. Report the requested RAM and limiting capacity.

## Capabilities

### New Capabilities

- `guest-boot-preflight` — Extends guest RAM admission to Linux deployments with memory controllers. This additive requirement shares the capability introduced by the completed, unarchived `validate-guest-boot-inputs` proposal.

## Impact

Touches `hostResourceLimits`, resource validation, Linux tests and the operator documentation. The limit applies per VM in both storage modes.
