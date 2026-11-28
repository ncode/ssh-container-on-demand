## Why

Linux currently checks only whether the KVM pathname opens and whether any ELF note contains a PVH entry. Both tests can accept a host or kernel that the backend rejects on every connection.

## What Changes

Query the KVM API on the opened descriptor before preparing the OCI image. For an x86 ELF, enforce the high-memory entry floor and interpret all PT_NOTE segments in program-header order while retaining checks on every file-backed load extent.

## Capabilities

### Modified Capabilities

- `guest-boot-preflight` — Verify Linux kernel and KVM compatibility before image preparation.

## Impact

Check API failures and valid KVM on Linux. Preserve errors for missing devices and executables. Exercise ELF entries immediately below and at 1 MiB, and note segments in both orders. Keep the native x86 kernel acceptance and existing malformed-load checks.
