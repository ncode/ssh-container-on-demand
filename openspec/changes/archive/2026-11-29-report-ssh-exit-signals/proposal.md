## Why

A direct command terminated by a signal currently looks like an ordinary exit with status one and receives a synthetic stderr diagnostic.

## What Changes

Inspect the direct child's wait status after output draining. Emit SSH exit-signal with the signal name and core-dump flag for signal termination. Continue sending numeric status for normal exits.

## Capabilities

### Modified Capabilities

- `guest-ssh-sessions` gains the requirement “SSH clients receive direct termination signals”.

## Impact

Share the existing command completion path for pipe and terminal sessions. Use SSH signal names without the SIG prefix for standard protocol signals and an extension name for Linux-specific signals. Preserve stderr as command output.
