## Purpose

Keep the signed host executable and its embedded Linux guest buildable with a documented toolchain and checked against the audited advisories.

## ADDED Requirements

### Requirement: Release builds isolate target-specific guest bytes

Independent builds with distinct output paths SHALL each embed the Linux bootstrap compiled for their own target architecture, including when their compilation and packaging steps overlap in one checkout.

#### Scenario: Overlapping targets

- **WHEN** Linux amd64 and arm64 guest compilation completes in one checkout before either host build finishes embedding
- **THEN** each finished service contains its own verified guest payload and the embedded ELF machine matches the target

#### Scenario: Peer build stops early

- **WHEN** one of two overlapping builds fails or is interrupted after guest compilation
- **THEN** the other build can finish and verify its own output and the next build selects the correct bootstrap

#### Scenario: Incorrect or missing payload

- **WHEN** package verification is given a service with a missing bootstrap or a guest built for the other architecture
- **THEN** verification fails with a guest-payload diagnostic for that artifact

#### Scenario: Native release

- **WHEN** a supported native build is packaged using the documented Make targets
- **THEN** the resulting service boots the matching guest and the Darwin release retains the required signing entitlement
