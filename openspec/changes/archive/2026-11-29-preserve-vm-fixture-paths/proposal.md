## Why

Make splits the arguments of its abspath function at whitespace. A valid kernel can pass the release checksum gate and reach the acceptance runner under a different pathname.

## What Changes

Pass the executable and kernel as individual quoted pathnames to the test runner. Support relative and absolute inputs including spaces, because go test runs the package in its own working directory.

## Capabilities

### Modified Capabilities

- `release-build` gains the requirement “Packaged VM tests preserve filesystem path arguments”.

## Impact

Anchor relative paths to the recipe's working directory before invoking Go. Keep absolute inputs intact and leave normal executable building and kernel checksum verification in place.
