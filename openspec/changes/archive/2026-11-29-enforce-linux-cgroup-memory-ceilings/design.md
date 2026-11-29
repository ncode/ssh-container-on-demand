## Context

On Linux, hostResourceLimits uses Sysinfo.Totalram. The RAM planner and both worker paths already funnel through resource validation. A systemd unit or container can inherit a finite memory controller limit several directories above its own membership.

## Goals / Non-Goals

Bound each VM’s requested memory by constraints visible to the serving process. This is an admission ceiling. Other processes, concurrent guests and hypervisor overhead still affect runtime memory availability.

## Decisions

1. Read the process’s cgroup membership and mount information. Match the controller, mount root and mount point, accounting for namespace-relative paths, non-default mounts and escaped mount fields. Walk the applicable visible ancestor chain up to that mount root. For v2 use memory.max. For a v1 memory hierarchy use memory.limit_in_bytes and the applicable hierarchical ceiling where supplied. Handle hybrid systems according to the controller actually governing memory.

2. Take the minimum of physical RAM and applicable finite hard limits in bytes, then round down to MiB. Treat v2 max and v1 unlimited sentinel values as unbounded. A numeric zero is a real ceiling. Ignore soft or throttling controls such as memory.high. When the memory controller is genuinely absent, use physical RAM. If an applicable limit cannot be read or parsed, fail with a capacity-discovery diagnostic. Resolve absent per-level files from controller placement and ancestry so a disabled controller is distinguishable from a read error.

3. Share the ceiling computation at startup and on worker launch. Compare both automatic and explicit allocations in RAM and ext4 modes. A VM above the cap must fail before listening on startup or before backend launch on revalidation. Include the requested/required MiB, effective maximum and limiting source in errors. Preserve the configured value when it fits.

## Risks / Trade-offs

Cgroup namespaces can hide outer limits. Document the visibility boundary and avoid promising memory reservation. Use synthetic membership/mount/controller files for edge cases and a disposable delegated cgroup on Linux to exercise real discovery without forcing an OOM.
