## 1. Export the final image

- [x] 1.1 Add a two-layer fixture with distinct contents and ownership. Exercise deletion of the original hard-link name, replacement at that name, surviving aliases, ordinary whiteouts and opaque directories through export and unpack.
- [x] 1.2 Correct the merge at the exporter boundary. Assert file bytes, shared inode identity and final name absence, including forward links. Keep payload storage bounded and clean up incomplete exports.
- [x] 1.3 Version the flattened cache and retain atomic publication. Test a prior-format entry, a cache hit, interrupted preparation and concurrent publishers using the same image digest.

## 2. Restore guest metadata

- [x] 2.1 Keep bulk extraction confined and unprivileged. Finalize numeric owner/group and safe mode for files and directories before provisioning. Apply ownership to symlinks without following them.
- [x] 2.2 Test distinct UID and GID, implicit directories, directory sticky bits, cleared set-ID bits, alias identity and root-confined metadata changes. Verify account provisioning still creates the configured writable home.

## 3. Plan and format ext4

- [x] 3.1 Compute distinct inode and block demand from the final archive once on cold and warm startup. Include implicit directories, provisioning and filesystem metadata. Pass the plan consistently through validation, worker invocation and formatting.
- [x] 3.2 Exercise a many-file fixture against an actual formatted ext4 superblock. Unpack it with sufficient capacity and verify that a layout which cannot fit is rejected before listening. Retain the RAM sizing and existing limit tests.
- [x] 3.3 Update disk sizing guidance. Boot a representative image in both storage modes and check root-owned binaries, a non-root-owned fixture, sticky temporary directory and writable home.

The exporter, cache and guest metadata regressions passed with the race suite. A signed build booted the 21,000-file fixture in ext4 and RAM, with restored numeric ownership and sticky mode, a confined symlink, a shared hard link inode and a writable home. The ext4 checks verified real free inode and block counts and rejected insufficient capacity. Open Code Review provided file selection for local review and excluded README.md and the four changed Go test files. Those files were checked locally.
