## ADDED Requirements

### Requirement: Truthful SSH process startup

The server SHALL acknowledge shell and exec success only after the requested process has started.

#### Scenario: A channel requests a shell whose working directory cannot be entered

- **WHEN** a channel requests a shell whose working directory cannot be entered
- **THEN** the request fails and an independent healthy channel remains usable.

### Requirement: Complete pipe output under flow control

For non-PTY commands the service SHALL deliver queued direct-child stdout and stderr before the direct exit status while bounding waits on descendants.

#### Scenario: An authenticated peer pauses stream consumption past the ordinary pipe drain interval and then resumes

- **WHEN** an authenticated peer pauses stream consumption past the ordinary pipe drain interval and then resumes
- **THEN** both streams match their original bytes and the direct status is preserved.

### Requirement: Independent terminal dimensions

Initial and subsequent windows SHALL apply representable supplied character and pixel dimensions while preserving dimensions left unspecified on resize.

#### Scenario: A window update supplies only columns and pixel width

- **WHEN** a window update supplies only columns and pixel width
- **THEN** the new values are visible through the terminal and existing rows and pixel height survive.
