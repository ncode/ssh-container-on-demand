## Why

Release verification hashes a path before building. The acceptance harness opens the path again, so a fixture update during the build can substitute different bytes.

## What Changes

The release target SHALL take a private copy of the selected kernel, verify the checksum of that copy before building, and pass the same snapshot to the native acceptance harness.

## Capabilities

### Modified Capabilities

- `release-build` gains the requirement “Release acceptance boots the checksum-verified kernel snapshot”.

## Impact

Only release-check changes its fixture lifetime. Image digest pinning, native target selection, space-containing paths and named test results retain their behavior.
