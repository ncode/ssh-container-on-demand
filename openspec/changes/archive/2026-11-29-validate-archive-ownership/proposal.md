## Why

The host accepts reserved numeric owner IDs which the guest metadata pass rejects on every boot.

## What Changes

Validate UID and GID on surviving filesystem entries before publishing a cold export and when admitting an existing cache. Keep guest validation at extraction.

## Capabilities

### Modified Capabilities

- `guest-root-filesystem` gains the requirement “Host admission validates final numeric ownership”.

## Impact

Use a single numeric range check in code shared by the host and guest. Apply it after layer merging so an invalid owner on a deleted file cannot reject the final image. Root mount metadata follows its existing special treatment.
