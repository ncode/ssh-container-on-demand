## Context

The key parser accepts a valid PEM block surrounded by unrelated bytes. The service currently embeds the entire file and reads it without a size limit.

## Decisions

Bound reads even if the file grows. Reject leading material, multiple blocks, malformed envelopes and trailing non-whitespace. Keep file ownership, permissions, publication, and pending-key recovery checks. Preserve valid identities across upgrades.

## Verification

- When a valid key has surrounding whitespace, verify that the same signing identity is loaded and only its PEM block enters the guest input.
- When there is other text, an extra PEM block, or more than 64 KiB, verify that the canonical key is rejected without replacement or logging its contents.
- When an invalid pending file exists without a canonical key, verify that existing recovery regenerates a valid private candidate.
