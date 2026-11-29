## Why

Go test can exit successfully when an inherited filter suppresses the entire native acceptance suite. A green release target then says nothing about guest boot.

## What Changes

The native release check SHALL require passing results for kernel preflight, the real guest suite, its ext4 and RAM cases, and a successful test process.

## Capabilities

### Modified Capabilities

- `release-build` gains the requirement “Release verification requires named passing tests”.

## Impact

The native fixture checksum and image pin checks still precede the run. The ordinary Go suite remains usable without VM fixtures.
