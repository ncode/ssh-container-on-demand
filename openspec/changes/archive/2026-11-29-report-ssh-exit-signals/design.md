## Context

A direct command terminated by a signal currently looks like an ordinary exit with status one and receives a synthetic stderr diagnostic.

## Goals

The guest SHALL report a direct child terminated by a signal through SSH exit-signal after pending command output, preserving stderr and the core-dump indication. Normal exits SHALL retain their numeric status.

## Decisions

Share the existing command completion path for pipe and terminal sessions. Use SSH signal names without the SIG prefix for standard protocol signals and an extension name for Linux-specific signals. Preserve stderr as command output.

## Verification

- **Signaled command.** When a direct command terminates with SIGTERM on a pipe or PTY channel, the client receives TERM and the command's final output without a server-generated stderr line.
- **Numeric failure.** When a command exits normally with status one, the client receives exit-status one and no exit-signal.
