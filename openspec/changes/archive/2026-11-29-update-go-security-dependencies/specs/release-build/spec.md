## Purpose

Keep the signed host executable and its embedded Linux guest buildable with a documented toolchain and checked against the audited advisories.

## ADDED Requirements

### Requirement: Supported release build

The documented minimum Go version SHALL be 1.26.0. The release build SHALL produce a signed macOS executable containing a Linux ARM64 guest bootstrap built from the same dependency graph.

#### Scenario: Clean checkout

- **WHEN** a maintainer runs the documented build with the supported SDK and Go toolchain
- **THEN** the host executable verifies with the virtualization entitlement and a real guest accepts public-key login in both storage modes

### Requirement: Coverage of audited advisories

Source checks for the production macOS host and Linux ARM64 guest SHALL report no affected call paths for GO-2026-6865, GO-2026-5970, GO-2020-0036, GO-2026-6355, GO-2026-6354 or GO-2026-6303.

#### Scenario: Both build targets are checked

- **WHEN** the two production entry points are scanned with their target build settings
- **THEN** the output identifies each target and none of the six audited advisories are reported as called on either target
