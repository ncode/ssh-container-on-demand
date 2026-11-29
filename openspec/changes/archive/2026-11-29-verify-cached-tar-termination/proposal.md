## Why

A cached tar can end after a complete file and lose all subsequent entries. The general-purpose tar reader accepts this as EOF, so both storage planners can admit a partial image.

## What Changes

The service SHALL reject a cached flattened archive missing either of its two zero termination blocks at the end of the final entry, before accepting SSH connections in either storage mode.

## Capabilities

### Modified Capabilities

- `oci-layer-index` gains the requirement “Cached archive admission verifies tar termination”.

## Impact

Apply the check to the pinned archive descriptor used by both planners. Valid existing exports including empty archives remain usable.
