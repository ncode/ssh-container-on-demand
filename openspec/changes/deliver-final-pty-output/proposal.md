## Why

Review finding 5 at `8088bbe`. The PTY drain timer runs while the SSH channel writer is waiting for receive-window credit. It can close a successful command’s channel before a connected reader obtains its final bytes.

## What Changes

- Drain the direct command’s queued output before exit status, including through a slow reader.
- Keep a bounded wait for descendants that retain a terminal and prompt cancellation when a channel closes.

## Capabilities

### New Capabilities

- `guest-ssh-sessions` — Drain the direct command’s queued output before exit status, including through a slow reader.

## Impact

PTY relay and completion ordering in the guest SSH server and packaged terminal tests.
