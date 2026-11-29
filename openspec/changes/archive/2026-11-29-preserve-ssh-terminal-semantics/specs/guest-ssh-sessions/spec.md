## Purpose

Give interactive SSH channels predictable terminal I/O, resizing, exit status and process cleanup.

## ADDED Requirements

### Requirement: Terminal resizing is available at PTY allocation

A PTY channel SHALL accept resize requests before shell or exec startup. Startup SHALL use the latest accepted dimensions and continue to service resize and close requests.

#### Scenario: Resize before starting

- **WHEN** a client allocates a 24-by-80 terminal, sends two dimension changes and starts a shell
- **THEN** the shell starts within the test deadline and reports the last requested size on its first size query

#### Scenario: Close before starting

- **WHEN** a client closes a resized PTY channel before requesting a command
- **THEN** the handler releases its resources and a sibling channel can execute a command

### Requirement: PTY output preserves terminal bytes

For a consuming client, the SSH relay SHALL deliver the ordered bytes produced by the guest terminal master, including its terminal driver’s selected newline handling.

#### Scenario: Raw output

- **WHEN** the guest disables output post-processing and writes the bytes 41 0a 42
- **THEN** the client receives exactly 41 0a 42 and the direct command’s exit status

#### Scenario: Cooked output

- **WHEN** the guest enables newline-to-CRLF processing and prints one newline
- **THEN** the client receives one CRLF and all final bytes regardless of relay read boundaries

### Requirement: Channel closure terminates the surviving foreground job

Channel closure SHALL terminate the owned foreground processes and reap the direct child even when the foreground process-group leader has already exited. Other channels on the transport SHALL remain usable.

#### Scenario: Reaped group leader

- **WHEN** a PTY pipeline still has a live foreground member after its leader was reaped and the client closes that channel
- **THEN** the remaining member and shell terminate within the existing bounded cleanup interval and a sibling command completes

#### Scenario: Direct exit while a descendant holds the terminal

- **WHEN** a direct shell exits with status 23 while a descendant holds the slave open past the drain interval
- **THEN** the consuming client receives the direct exit status after bounded draining and an unrelated job continues running
