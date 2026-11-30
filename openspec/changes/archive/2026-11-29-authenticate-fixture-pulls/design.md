## Context

The release harness pulls the base fixture anonymously even when the service can access the same image using configured registry credentials.

## Goals

The acceptance harness SHALL resolve its base image with the service's registry keychain and Linux host architecture selection, including digest-pinned images in private registries.

## Decisions

Reuse the production image resolution entry point for the reference and host platform. Use disposable test credentials and a local registry to exercise the authenticated pull. Leave the service subprocess's isolated cache and credentials intact.

## Verification

- **Private fixture.** When the maintainer supplies valid registry credentials and a digest-pinned image for the host architecture, the harness retrieves the image and can build the local test fixture.
- **Unavailable credentials.** When credentials required for the base image are missing, the harness reports an image resolution error and the private fixture stays inaccessible.
