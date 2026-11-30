## Purpose

Release per-connection resources when their owner disappears and give an operator the cause of configuration or guest startup failures.

## ADDED Requirements

### Requirement: Worker lifetime follows the serving process

A worker that has started SHALL stop its VM, exit and remove its own per-connection state within bounded teardown time if the parent disappears. The cleanup SHALL preserve other active workers’ state and shared assets.

#### Scenario: Parent lost during boot

- **WHEN** the parent exits abruptly after the worker starts and before SSH becomes ready
- **THEN** the worker exits, its private directory is removed, and no VM remains allocated for that connection

#### Scenario: Parent lost during relay

- **WHEN** the serving process disappears during an active connection while a separate server is running
- **THEN** the affected guest and private state are released and the separate server and its client continue operating

### Requirement: Fatal initialization ends the boot attempt

On an unrecoverable initialization error, the guest SHALL report the failing stage and initiate shutdown. Once the worker observes the stop before readiness, the host SHALL end that boot attempt, report the available cause, clean up and release the slot without waiting for the configured boot deadline.

#### Scenario: Invalid guest filesystem

- **WHEN** a valid archive lacking the required shell fails guest initialization while boot time remains
- **THEN** the client is disconnected promptly, the service reports the guest setup failure and a subsequent connection can use the slot

#### Scenario: Guest never signals a result

- **WHEN** a VM neither reaches readiness nor reports a fatal error
- **THEN** the configured boot timeout still ends the attempt and releases its resources

### Requirement: Configuration diagnostics preserve the cause

The service command SHALL return a failing exit status with a diagnostic identifying the selected configuration and distinguishing a missing file from unreadable or malformed input. It SHALL report the error before image preparation or listener startup.

#### Scenario: Missing configuration

- **WHEN** the selected file does not exist
- **THEN** the diagnostic identifies the file and the missing-file cause

#### Scenario: Invalid configuration

- **WHEN** the selected file exists but contains malformed YAML
- **THEN** the diagnostic identifies the file and includes the parse cause, with a line number when the parser provides one

#### Scenario: Unreadable configuration

- **WHEN** the selected file exists but the process cannot read it
- **THEN** the diagnostic reports the read failure and its cause
