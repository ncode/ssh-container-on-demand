## Context

The ext4 formatter probes the process temporary directory while workers allocate disks beneath a fixed state directory. Mount options and free space can differ.

## Decisions

Use one host directory constant for handoff lookup, worker allocation and the ext4 probe. Preserve unlink-before-format and exclusive private disk creation. The probe checks current formatting feasibility. Concurrent sessions can still consume space later.

## Verification

- When the process temporary directory points elsewhere, verify that both private worker state and the unlinked format probe use the worker storage parent.
- When formatting succeeds, fails or is canceled, verify that the probe has zero names while allocated and releases storage on close.
