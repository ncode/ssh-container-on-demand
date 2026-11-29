## Why

Review finding 13 at `8088bbe`. Existing smoke tests write to one guest and separately authenticate two clients. They do not compare the two writable roots while both connections are live.

## What Changes

- Add a packaged acceptance test for the canonical isolation scenario in both storage modes.
- Demonstrate sharing across channels on one transport, independence across transports and clean teardown.

## Capabilities

### New Capabilities

- `packaged-service-verification` — Add a packaged acceptance test for the canonical isolation scenario in both storage modes.

## Impact

The real guest test harness on Linux KVM and Apple silicon macOS. This proposal adds acceptance coverage.
