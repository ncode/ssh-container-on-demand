## Why

A partial x86-64 kernel can contain a readable PVH entry byte while the ELF file ends inside a loadable segment. Today that kernel passes preflight, so the service can download an image and accept connections that fail to boot.

## What Changes

- Validate file extents for every file-backed loadable ELF segment before accepting a PVH entry.
- Reject truncation and invalid size arithmetic during kernel selection, with a diagnostic identifying the kernel setting.

## Capabilities

### New Capabilities

- `guest-boot-preflight` — Extend the PVH preflight contract in `validate-guest-boot-inputs`.

## Impact

`KernelPath`, `hasPVHEntry`, ELF fixtures and Linux startup tests. This concerns the x86-64 direct-boot format.
