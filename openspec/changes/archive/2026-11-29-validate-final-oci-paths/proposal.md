## Why

Review findings 10, 12 at `8088bbe`. The storage planners accept final names the guest filesystem cannot create. OCI hard-link resolution can also move a relative symlink to a depth where its target violates the documented root boundary.

## What Changes

- Validate final pathname components and symlink target byte lengths for the selected storage mode, including implicit parents.
- Resolve relative symlink policy at every surviving alias and apply the same checks to existing warm archives.

## Capabilities

### New Capabilities

- `guest-root-filesystem` — Validate final pathname components and symlink target byte lengths for the selected storage mode, including implicit parents.

## Impact

OCI layer merging and flattened tar records, ext4 and RAM admission, and packaged extraction checks.
