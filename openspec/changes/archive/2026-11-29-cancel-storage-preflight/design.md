## Context

A named pipe configured as the public key can block shutdown indefinitely. Storage inspection and ext4 probe formatting ignore cancellation, and the listener can be announced after cancellation.

## Goals

Read the configured key from a nonblocking regular-file handle under an explicit size bound. Propagate startup cancellation through storage planning, formatting and listener creation.

## Decisions

Accept ordinary public-key files and symlinks to regular files. Bound the read even if the file grows. Check cancellation while reading archive metadata and during ext4 formatter I/O; retain normal worker formatting. Preserve existing capacity diagnostics and release held files on all error paths. Check cancellation when binding and before reporting the address.

## Verification

1. Exercise a named pipe without a writer, a normal key and an oversized key. Report the configuration setting and terminate promptly.
2. Check cancellation in archive scanning, planning, ext4 formatting and listener publication. Verify no readiness message and no retained probe on canceled startup.
