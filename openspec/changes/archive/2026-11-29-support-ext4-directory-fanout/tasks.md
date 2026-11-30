## 1. Implementation and acceptance

- [x] 1.1 Verify the formatted ext4 superblock enables directory indexing and large subdirectory counts on probe and worker formats.
- [x] 1.2 Exercise a packaged disk guest with 64,999 sibling directories and verify the extracted count, retaining the existing hard-link ceiling tests.

## Verification

The original ext4 probe and private-disk formats lacked directory-index and large-subdirectory flags at 1 KiB and 4 KiB block sizes. The revised formatter passed the superblock checks and existing file-link geometry tests. Packaged macOS and Linux KVM guests authenticated and counted all 64,999 sibling directories.
