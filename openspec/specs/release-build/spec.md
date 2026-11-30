# release-build Specification

## Purpose
Keep the signed host executable and its embedded Linux guest buildable with a documented toolchain and checked against the audited advisories.

## Requirements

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

### Requirement: Coordinated binary replacement

The operator guide SHALL define upgrade and rollback ordering for services that re-execute workers from the installed path.

#### Scenario: An operator deploys a binary with a different private worker protocol

- **WHEN** an operator deploys a binary with a different private worker protocol
- **THEN** the old service and workers have exited before replacement, and the restarted service authenticates a smoke connection with the existing host identity.

### Requirement: Native release check with pinned fixtures

Before publication, a release candidate SHALL pass the packaged VM acceptance suite on Apple silicon and Linux KVM. The release check SHALL build a native executable, require an OCI image pinned by SHA-256 digest, and verify the configured kernel checksum before running the suite.

#### Scenario: Verify the candidate on supported backends

- **WHEN** a maintainer runs `make release-check` on each native host with the corresponding pinned fixtures
- **THEN** the target tests that host's release executable in both storage modes and returns failure for a build or acceptance failure

#### Scenario: Fixture or build target mismatch

- **WHEN** the image is supplied by tag alone, the kernel checksum does not match, or the requested target is not native
- **THEN** the release check fails before building the executable

### Requirement: Packaged VM tests preserve filesystem path arguments

The documented test and release targets SHALL pass the selected native executable and checksum-verified kernel to the Go harness as complete absolute pathnames, including whitespace in directory and file names.

#### Scenario: Relative and absolute fixtures

- **WHEN** a relative or absolute binary or kernel path contains spaces
- **THEN** the runner opens the selected file from its package working directory

#### Scenario: Simple paths

- **WHEN** the documented default executable and a plain kernel pathname are supplied
- **THEN** the runner receives the same files as before

### Requirement: Release verification requires named passing tests

The native release check SHALL require passing results for kernel preflight, the real guest suite, its ext4 and RAM cases, and a successful test process.

#### Scenario: Filtered suite

- **WHEN** an inherited filter omits all tests or one required storage mode
- **THEN** verification fails and identifies missing pass evidence

#### Scenario: Complete suite

- **WHEN** the packaged service passes kernel preflight and the guest tests in both modes
- **THEN** verification succeeds only if the test process also succeeds

### Requirement: Release acceptance boots the checksum-verified kernel snapshot

The release target SHALL take a private copy of the selected kernel, verify the checksum of that copy before building, and pass the same snapshot to the native acceptance harness.

#### Scenario: Replacement during build

- **WHEN** the source pathname is atomically replaced after verification
- **THEN** the harness reads the original verified bytes from a private snapshot

#### Scenario: Fixture mismatch

- **WHEN** the copy does not match the expected digest
- **THEN** the target fails before building and removes the snapshot

#### Scenario: Test process failure

- **WHEN** the nested acceptance target fails
- **THEN** the release target returns failure and cleans its private copy
