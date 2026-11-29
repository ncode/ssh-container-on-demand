## Why

A signed service built without its guest bootstrap passed every real-guest smoke assertion in both storage modes. The test executable supplied its own initramfs and exercised the release executable only as a worker.

## What Changes

- Drive the installed build through the public `serve` command and verify guest behavior against a pinned test host key.
- Check a deliberately incomplete package through the same entry point and make packaging failures attributable.
- Retain the ext4 and RAM checks and isolate the test registry, cache, ports and keys.

## Capabilities

### New Capabilities

- `packaged-service-verification` Verifies the selected release executable from configuration load through authenticated guest command and teardown.

### Modified Capabilities

## Impact

Touches `make test-vm`, `internal/microvm/real_guest_test.go` and the developer instructions. Establish this test first so the other four changes can use it for acceptance.
