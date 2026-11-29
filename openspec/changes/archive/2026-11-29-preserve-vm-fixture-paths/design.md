## Context

Make splits the arguments of its abspath function at whitespace. A valid kernel can pass the release checksum gate and reach the acceptance runner under a different pathname.

## Goals

The documented test and release targets SHALL pass the selected native executable and checksum-verified kernel to the Go harness as complete absolute pathnames, including whitespace in directory and file names.

## Decisions

Anchor relative paths to the recipe's working directory before invoking Go. Keep absolute inputs intact and leave normal executable building and kernel checksum verification in place.

## Verification

- **Relative and absolute fixtures.** When a relative or absolute binary or kernel path contains spaces, the runner opens the selected file from its package working directory.
- **Simple paths.** When the documented default executable and a plain kernel pathname are supplied, the runner receives the same files as before.
