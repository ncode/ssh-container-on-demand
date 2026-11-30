## Context

An image with a surviving FIFO can be fully exported and cached although neither storage mode can unpack it. The error arrives after publication.

## Decisions

Check types in the shared final index after whiteouts and hard-link resolution, before payload streaming. The canonical data entry determines support for aliases. Reuse the check on existing cache archives. Preserve the existing storage-specific size and link checks.

## Verification

- When the final tree contains a FIFO or device node, verify that preparation fails with the path and type and leaves no published or staging file.
- When a later layer removes or replaces the last unsupported name with supported contents, verify that the flattened archive can be prepared.
- When an existing archive contains an unsupported node, verify that admission rejects the archive in either storage mode.
