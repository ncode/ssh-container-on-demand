## Purpose

Give SSH clients reliable terminal setup and accurate session request acknowledgements.

## ADDED Requirements

### Requirement: PTY allocation applies requested terminal modes

The guest SHALL configure supported SSH terminal modes on the allocated slave before acknowledging a PTY request, for shell and exec sessions alike. Empty mode lists SHALL preserve terminal defaults.

#### Scenario: Modes visible on first command

- **WHEN** the client requests disabled ECHO and a supported output-processing setting before starting a session
- **THEN** the first guest command observes the requested attributes and the initial input and output obey them

#### Scenario: Malformed request

- **WHEN** a known mode has a truncated value
- **THEN** the server rejects that allocation, releases the temporary terminal and can accept a subsequent valid request on the channel

#### Scenario: Per-channel defaults

- **WHEN** a second channel allocates a PTY with default modes while a first uses custom modes
- **THEN** the second channel retains its defaults and both retain normal resize behavior

### Requirement: Unsupported SSH requests receive truthful replies

The service SHALL reject environment-variable and agent-forwarding requests while those features are unsupported. Its existing fixed command environment SHALL remain authoritative.

#### Scenario: Requested environment

- **WHEN** a client requests a variable with a reply before command launch
- **THEN** the request receives failure and the variable is absent from the child environment

#### Scenario: Forwarding request

- **WHEN** a client requests agent forwarding with a reply
- **THEN** the request receives failure, no forwarding socket is supplied and subsequent shell or exec requests still work

#### Scenario: Request without a reply

- **WHEN** a client sends either unsupported request without requesting a reply
- **THEN** the server sends no unsolicited reply and the request has no effect
