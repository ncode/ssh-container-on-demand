## Why

Review finding 3 at `8088bbe`. Cold identity creation and pending-key recovery can wait indefinitely for a live holder of the host-key publication lock. Service shutdown during this wait cannot finish normally.

## What Changes

- Carry startup cancellation to the contended lock and stop a cancelled waiter before it changes cache entries.
- Preserve validated read-only reuse and recovery of the winning identity.

## Capabilities

### Modified Capabilities

- `disposable-ssh-guests` — Carry startup cancellation to the contended lock and stop a cancelled waiter before it changes cache entries.

## Impact

The serve command, initramfs construction and host-key cache publication.
