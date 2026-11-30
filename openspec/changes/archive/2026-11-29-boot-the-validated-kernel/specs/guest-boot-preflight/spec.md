## Purpose

Validate usable guest kernel artifacts and preserve their identity through native boot.

## ADDED Requirements

### Requirement: ARM64 preflight requires kernel payload

ARM64 startup SHALL reject an Image consisting solely of its header, including one bearing valid magic. Validation SHALL precede image preparation and listener creation while accepting supported modern and legacy bootable Images.

#### Scenario: Header only

- **WHEN** an otherwise correctly identified 64-byte ARM64 header is the entire file
- **THEN** startup reports the kernel setting and missing payload, performs zero registry requests and opens no listener

#### Scenario: Supported kernels

- **WHEN** a bootable current Image or supported legacy Image with a zero size field is configured
- **THEN** preflight accepts it and a packaged guest can boot with the applicable page-size policy

### Requirement: Workers boot the kernel selected at service startup

Each service generation SHALL bind validation, page-size inspection and native boot to the same selected artifact across atomic replacement or unlink of its configured name. Restart SHALL select and validate the artifact currently configured.

#### Scenario: Path replaced after startup

- **WHEN** the configured kernel is atomically replaced after validation and before two workers launch
- **THEN** both workers boot the originally selected kernel with its corresponding page-size assumptions

#### Scenario: Path removed and service restarted

- **WHEN** the configured name is removed while the service is running
- **THEN** existing service admissions can still boot the selected kernel and a fresh startup reports the missing configuration input

#### Scenario: Invalid replacement

- **WHEN** a fresh service starts against an incompatible replacement
- **THEN** it rejects the replacement before registry or listener activity under the existing architecture-specific checks
