## ADDED Requirements

### Requirement: Acceptance fixtures use configured registry credentials

The acceptance harness SHALL resolve its base image with the service's registry keychain and Linux host architecture selection, including digest-pinned images in private registries.

#### Scenario: Private fixture

- **WHEN** the maintainer supplies valid registry credentials and a digest-pinned image for the host architecture
- **THEN** the harness retrieves the image and can build the local test fixture

#### Scenario: Unavailable credentials

- **WHEN** credentials required for the base image are missing
- **THEN** the harness reports an image resolution error and the private fixture stays inaccessible
