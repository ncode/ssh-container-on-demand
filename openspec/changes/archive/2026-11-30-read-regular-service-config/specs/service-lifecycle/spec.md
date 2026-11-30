## ADDED Requirements

### Requirement: Configuration is read from one verified regular file

The service SHALL open its selected configuration without blocking on a FIFO, require a regular file, and parse from the same verified descriptor.

#### Scenario: Special file

- **WHEN** an explicit path or discovered candidate is a FIFO with no writer
- **THEN** startup fails promptly with a configuration path diagnostic

#### Scenario: Valid symlink

- **WHEN** the selected name links to a regular configuration file
- **THEN** the selected extension determines how its contents are decoded

#### Scenario: Invalid input

- **WHEN** the selected file is absent or malformed
- **THEN** startup reports the selected path and original cause
