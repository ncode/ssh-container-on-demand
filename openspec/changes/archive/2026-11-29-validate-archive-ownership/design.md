## Context

The host accepts reserved numeric owner IDs which the guest metadata pass rejects on every boot.

## Goals

The host SHALL reject final inode owners outside the guest-supported range from zero through 4294967294 before accepting connections in either storage mode and before publishing a new archive.

## Decisions

Use a single numeric range check in code shared by the host and guest. Apply it after layer merging so an invalid owner on a deleted file cannot reject the final image. Root mount metadata follows its existing special treatment.

## Verification

- **Invalid owner in either path.** When a surviving file has a negative ID or reserved UID or GID 4294967295 on cold export or cached admission, preparation fails with the affected pathname and an ownership diagnostic.
- **Valid final filesystem.** When invalid ownership is removed by a later layer or surviving owners are at either supported boundary, ownership validation permits the final filesystem.
