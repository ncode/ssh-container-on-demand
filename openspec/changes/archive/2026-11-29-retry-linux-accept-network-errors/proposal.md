## Why

Linux can report a network failure on a queued connection through accept. Treating that failure as permanent tears down every admitted guest and discards its writable state.

## What Changes

On Linux the service SHALL retry the TCP pending network errors documented by accept(2), keep established guests running, and resume admission after recovery.

## Capabilities

### Modified Capabilities

- `service-lifecycle` gains the requirement “Linux pending TCP errors preserve established sessions”.

## Impact

The change affects host admission. Existing temporary-resource handling, permanent-error propagation and shutdown still apply on both supported platforms.
