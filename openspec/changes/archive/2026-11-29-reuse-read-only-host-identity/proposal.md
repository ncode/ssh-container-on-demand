## Why

A service with a complete image cache and a valid preprovisioned SSH host key now requires write access just to open a lock. This prevents startup from an otherwise usable read-only cache.

## What Changes

- Allow validated reuse of the canonical key when the reserved pending entry is absent.
- Route creation, recovery and ambiguous filesystem observations through the existing locked protocol.

## Capabilities

### Modified Capabilities

- `disposable-ssh-guests` — Restore read-only reuse alongside the publication guarantees in `recover-host-key-publication`.

## Impact

`stableHostKey` and `publishHostKey` in `internal/microvm/hostkey.go`, cache permissions and packaged restart checks.
