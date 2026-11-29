## ADDED Requirements

### Requirement: Release verification requires named passing tests

The native release check SHALL require passing results for kernel preflight, the real guest suite, its ext4 and RAM cases, and a successful test process.

#### Scenario: Filtered suite

- **WHEN** an inherited filter omits all tests or one required storage mode
- **THEN** verification fails and identifies missing pass evidence

#### Scenario: Complete suite

- **WHEN** the packaged service passes kernel preflight and the guest tests in both modes
- **THEN** verification succeeds only if the test process also succeeds
