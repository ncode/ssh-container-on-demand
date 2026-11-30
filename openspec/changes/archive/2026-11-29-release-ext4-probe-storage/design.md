## Context

The current probe creates a temporary directory, formats a named sparse file, reopens it to read the superblock, and defers removal. The ext4 formatter already accepts a file-backed block device.

## Decisions

Split the formatter and superblock reader at the open-file boundary. Use anonymous storage where supported or create a unique file in the existing temp area and unlink it while empty, before truncating or writing any metadata. Format and inspect through the held file descriptor.

Avoid creating a per-probe directory. Retain the named private disk wrapper for real guests and keep inode counts, geometry, free-block calculation, error propagation and filesystem choices aligned with the current format path.

## Risks and verification

Sparse logical size is a poor accounting measure. During tests record allocated metadata blocks and last-reference release. If the portable fallback is killed between creation and unlink, any residual file must be empty and consume no formatted data blocks.
