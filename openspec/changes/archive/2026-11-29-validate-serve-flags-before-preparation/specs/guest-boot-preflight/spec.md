## ADDED Requirements

### Requirement: Invalid admission flags fail before preparation

The serve command SHALL reject nonpositive maximum connections and boot timeouts before opening the kernel, probing the backend, resolving an image or preparing guest credentials.

#### Scenario: Invalid options

- **WHEN** serve receives a zero or negative value for either admission flag
- **THEN** the corresponding flag diagnostic appears before any kernel, backend or registry error

#### Scenario: Valid options

- **WHEN** positive values are used with a missing kernel
- **THEN** normal startup reaches kernel validation
