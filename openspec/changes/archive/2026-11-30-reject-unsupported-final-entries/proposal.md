## Why

An image with a surviving FIFO can be fully exported and cached although neither storage mode can unpack it. The error arrives after publication.

## What Changes

Image export SHALL reject surviving entry types that the guest cannot extract before writing or publishing a flattened archive. Earlier unsupported entries removed or replaced by later layers SHALL be permitted.

## Capabilities

### Modified Capabilities

- `oci-layer-index` gains the requirement “Final archive types are checked before publication”.

## Impact

Cold export, warm-cache admission and operator diagnostics. Supported images keep their existing cache generation.
