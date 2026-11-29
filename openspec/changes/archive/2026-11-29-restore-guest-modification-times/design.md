## Context

Extracted files receive boot-time timestamps, which can reverse source and build-target ordering for tools inside the guest.

## Decisions

Restore the data-bearing inode once. Apply explicit directory times in the existing deepest-first finalization pass after child creation. Avoid following symlinks when applying timestamps. The mount root and paths deliberately changed by account provisioning or guest mounts retain their bootstrap semantics.

## Compatibility and verification

Preserve numeric ownership, safe mode bits and existing link handling. Implicit directories carry no image timestamp guarantee. Verify timestamps in real ext4 and RAM guests as well as the extraction test.
