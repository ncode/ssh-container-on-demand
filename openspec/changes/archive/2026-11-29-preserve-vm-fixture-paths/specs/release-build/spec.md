## ADDED Requirements

### Requirement: Packaged VM tests preserve filesystem path arguments

The documented test and release targets SHALL pass the selected native executable and checksum-verified kernel to the Go harness as complete absolute pathnames, including whitespace in directory and file names.

#### Scenario: Relative and absolute fixtures

- **WHEN** a relative or absolute binary or kernel path contains spaces
- **THEN** the runner opens the selected file from its package working directory

#### Scenario: Simple paths

- **WHEN** the documented default executable and a plain kernel pathname are supplied
- **THEN** the runner receives the same files as before
