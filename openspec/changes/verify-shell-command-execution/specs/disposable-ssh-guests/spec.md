## ADDED Requirements

### Requirement: Readiness proves command interpretation by the login shell

Before accepting SSH authentication in either storage mode, the guest SHALL execute a bounded probe through the configured login shell as the configured account and verify both its output and its exit status.

#### Scenario: Placeholder executable

- **WHEN** the image shell exits zero for every invocation without executing its arguments
- **THEN** the guest reports shell readiness failure, ends boot before authentication and releases the attempt

#### Scenario: Partial evidence

- **WHEN** a shell returns the expected status with incorrect output or prints the expected marker with the wrong status
- **THEN** the guest fails readiness and reports the shell initialization stage

#### Scenario: Usable shell

- **WHEN** a valid shell reached through a supported guest symlink executes the probe
- **THEN** the guest can authenticate and execute a subsequent command as the configured UID

#### Scenario: Stalled shell

- **WHEN** the shell probe exceeds the readiness deadline
- **THEN** the guest fails readiness and cleans up the probe and its descendants
