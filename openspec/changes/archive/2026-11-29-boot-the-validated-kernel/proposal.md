## Why

Review findings 8, 9 at `8088bbe`. An ARM64 header with no payload passes startup validation. On both architectures workers reopen the configured pathname, so an atomic update can substitute a different kernel after validation.

## What Changes

- Reject header-only ARM64 Images before OCI resolution or listening.
- Make each server generation boot the kernel it validated at startup, including after replacement or removal of the configured pathname.

## Capabilities

### New Capabilities

- `guest-boot-preflight` — Reject header-only ARM64 Images before OCI resolution or listening.

## Impact

Kernel preflight, page-size discovery, private worker descriptors and both native boot loaders.
