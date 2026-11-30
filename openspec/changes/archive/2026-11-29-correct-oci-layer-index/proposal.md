## Why

The flattening pass can retain a stale regular file when an upper layer replaces it with a rejected link, and can discard an implicit directory when its last child is removed. It retains metadata before the output archive limit applies.

## What Changes

- Give every replacement a definitive outcome and preserve implicit directory identity across whiteouts.
- Bound metadata retained during indexing and export. Report the stage and constraint on failure.
- Introduce a new cache generation so existing incorrect results are rebuilt.

## Capabilities

### New Capabilities

- `oci-layer-index` Defines layer merge fidelity, bounded host metadata use and publication of corrected archives.

### Modified Capabilities

## Impact

Touches `internal/microvm/layers.go`, `oci.go`, cache tests and image preparation documentation. Supplies the flattened tree used by RAM admission.
