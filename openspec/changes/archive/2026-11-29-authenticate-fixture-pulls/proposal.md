## Why

The release harness pulls the base fixture anonymously even when the service can access the same image using configured registry credentials.

## What Changes

Resolve the base fixture using the same registry authentication and platform selection as production. Keep the generated fixture registry local to the test.

## Capabilities

### Modified Capabilities

- `packaged-service-verification` gains the requirement “Acceptance fixtures use configured registry credentials”.

## Impact

Reuse the production image resolution entry point for the reference and host platform. Use disposable test credentials and a local registry to exercise the authenticated pull. Leave the service subprocess's isolated cache and credentials intact.
