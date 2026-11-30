## ADDED Requirements

### Requirement: Ext4 preflight uses the worker storage directory

The startup formatter SHALL allocate its anonymous probe under the same parent directory used to create worker state, independently of the process temporary directory.

#### Scenario: Different temporary directory

- **WHEN** the process temporary directory points elsewhere
- **THEN** both private worker state and the unlinked format probe use the worker storage parent

#### Scenario: Probe lifetime

- **WHEN** formatting succeeds, fails or is canceled
- **THEN** the probe has zero names while allocated and releases storage on close
