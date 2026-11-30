## ADDED Requirements

### Requirement: Only one bounded private key enters the boot archive

Host-key loading SHALL accept one parseable private key in a file at most 64 KiB long, allow surrounding whitespace, and pass only the validated PEM block to guest preparation.

#### Scenario: Single key

- **WHEN** a valid key has surrounding whitespace
- **THEN** the same signing identity is loaded and only its PEM block enters the guest input

#### Scenario: Unexpected contents

- **WHEN** there is other text, an extra PEM block, or more than 64 KiB
- **THEN** the canonical key is rejected without replacement or logging its contents

#### Scenario: Invalid pending key

- **WHEN** an invalid pending file exists without a canonical key
- **THEN** existing recovery regenerates a valid private candidate
