## Why

The host and guest call packages covered by six Go advisory reports. Two SSH channel deadlock advisories reach the guest server. The source-address advisory concerns an authentication mode outside the current public-key configuration.

## What Changes

- Update the dependency graph to the versions verified in the audit and rebuild the embedded guest.
- **BREAKING** Raise the minimum Go toolchain from 1.25.7 to 1.26.0 and document it in the quick start.
- Verify both production entry points against the Go vulnerability database.

## Capabilities

### New Capabilities

- `release-build` covers host and guest build compatibility and advisory checks.

### Modified Capabilities

## Impact

Audit finding 2. Changes go.mod, go.sum and the documented prerequisites. The Makefile remains the signed build entry point. This update can ship first.
