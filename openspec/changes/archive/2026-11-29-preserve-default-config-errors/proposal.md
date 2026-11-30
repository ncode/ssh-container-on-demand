## Why

Default configuration discovery discards filesystem errors while looking for supported filenames. An operator can receive a missing-file diagnostic when the service actually lacks permission to search the directory.

## What Changes

- Preserve the first relevant filesystem error during default discovery and name the selected candidate in the diagnostic.
- Keep the current candidate order, supported formats and explicit configuration behavior.

## Capabilities

### New Capabilities

- `service-lifecycle` — Extends configuration diagnostics to errors encountered before a default file is selected. This additive requirement shares the capability introduced by the completed, unarchived `recover-failed-vms` proposal.

## Impact

Touches `cmd/root.go` and CLI subprocess tests. Configuration loading still precedes image preparation and opening the SSH listener.
