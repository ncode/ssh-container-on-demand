## Context

The host exports a read-only tar by manifest digest. The guest unpacks it as the login UID, then configures the home and account records. The ext4 formatter currently chooses an inode count from disk bytes alone.

## Goals / Non-Goals

Keep the existing image reference, archive size limit, disk-size setting and supported tar entry types. Perform Linux ownership operations inside the guest. The host needs no privilege to create an image filesystem.

## Decisions

1. **Resolve links while layer contents are available.** At the exporter boundary, test the existing library against the deletion and replacement fixtures. Adopt a corrected library implementation if it passes. Otherwise apply layers in manifest order to a path index that retains the shared file identity and backing data for every surviving alias. Apply whiteouts to lower-layer names, including opaque directories, before applying additions from the same layer. Replacing a name detaches that name from the old inode. Emit one data-bearing entry for each surviving regular inode and hard links for its other names. A post-pass over the old flat tar cannot recover discarded bytes. Index metadata first. Reopen the layers with surviving file data and stream only the selected payloads into the size-limited temporary output archive. This keeps scratch disk use within the archive cap even when earlier layers contain large deleted files.
2. **Publish a new cache generation.** Include an exporter format version in the rootfs cache name. Rebuild an old digest-only entry from its source image. Publish the complete new archive atomically using the current temporary-file pattern. Concurrent preparations may reuse the winning archive. Calculate sizing data from the winning, versioned archive once per server startup, including cache hits. This avoids synchronizing a second cache file. Leave the shared host key independent of archive versioning.
3. **Apply metadata before provisioning or mounting guest devices.** Keep bulk extraction unprivileged. After the extractor exits, use the read-only archive and a guest-root directory handle to restore owners and safe modes in a privileged finalization pass. Validate entry types, numeric IDs and rooted paths. Use no-follow ownership operations for symlinks, use one metadata source per linked inode and finalize directories deepest first. Set owners before final modes and translate the tar sticky bit explicitly. Give implicit parent directories deterministic root ownership. Retain the root mount’s protective flags, strip set-ID bits and preserve bootstrap overrides for the root mount, account records and home. A failed finalization fails the boot.
4. **Size for what ext4 will store.** Count unique inodes in the final tree, including implicit directories and symlinks. Count shared file content once. Allow for filesystem-reserved inodes, account provisioning, directory blocks, block rounding and format metadata. Pass the same plan through server validation, worker arguments and the formatter using its inode-count option. Maintain existing size and memory checks. Reject an infeasible layout during startup with the setting and constraint. Byte size alone cannot predict the number of files.

## Risks / Trade-offs

A cold export rereads layers with surviving file data. Cache hits reuse a complete archive. The metadata pass adds a sequential read in the guest. Measure boot completion against the existing timeout with the example image. Check that finalizing restrictive directories and Linux absolute symlinks produces the same result in ext4 and tmpfs. Check the actual formatted superblock against the plan.

## Migration Plan

The first start after upgrade may re-export an existing digest. Publish the new generation alongside the old one so a failed preparation or rollback cannot damage an archive used by an active server.
