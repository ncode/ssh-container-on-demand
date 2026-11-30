## Why

The host closes a working guest connection every 250 ms if its identification string is delayed. Retrying on the same schedule can exhaust a much longer boot timeout.

## What Changes

Readiness SHALL allow a responsive but delayed SSH identification to complete within the configured boot budget, preserve its bytes for the client, and stop on worker exit or cancellation.

## Capabilities

### Modified Capabilities

- `service-lifecycle` gains the requirement “Guest SSH readiness tolerates delayed banners”.

## Impact

Readiness timing and transport tests on both supported hosts. The TCP admission and SSH authentication deadlines retain their existing roles.
