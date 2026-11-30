## ADDED Requirements

### Requirement: Validated image identity through launch

Each service generation SHALL size, validate and attach the same opened read-only OCI archive in both storage modes.

#### Scenario: The archive pathname is replaced or removed after startup but before new guest connections

- **WHEN** the archive pathname is replaced or removed after startup but before new guest connections
- **THEN** new guests of the live generation can read the originally validated image, while a fresh startup selects and validates its own archive.
