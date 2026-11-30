# service-lifecycle Specification

## Purpose
Release connection-owned guest resources when a client disconnects during relay, while keeping active transports usable through idle periods and temporary stalls.

## Requirements

### Requirement: An observable client disconnect ends a blocked relay

On both supported host platforms, the service SHALL tear down a ready guest within five seconds of a peer end-of-stream or reset becoming observable on its accepted TCP socket during a blocked relay. Cleanup SHALL reap its worker, release the native guest, remove its private state and make the slot reusable independently of further guest I/O.

#### Scenario: Orderly close during a blocked guest write

- **GIVEN** the server is at capacity, a ready guest has stopped reading and the reverse relay is waiting for guest output
- **WHEN** the host receives the affected client's TCP end-of-stream while the forward write is blocked
- **THEN** within five seconds the affected worker has exited, its native allocation and private state are gone, and the server can admit a replacement
- **AND** an authenticated client in a separate occupied slot can still execute a command

#### Scenario: Reset with client bytes still queued

- **WHEN** the host observes a TCP reset with unread input queued and the guest still cannot accept more data
- **THEN** cleanup meets the same five-second bound without waiting for a successful read or write by the guest

#### Scenario: A live transport stalls and resumes

- **WHEN** a connected client is idle, or the guest stops reading for longer than five seconds and then resumes while the client remains connected
- **THEN** the same guest remains usable, and the relay delivers pending bytes exactly once in order, including any bytes accepted during boot

### Requirement: The surviving server recovers acknowledged worker state

When a worker exits abruptly after its state handoff, the surviving server SHALL reap it and reclaim the verified private state before releasing its admission slot. Native teardown and slot reuse SHALL satisfy the existing five-second target.

#### Scenario: Worker lost after native allocation

- **WHEN** an identified worker with an allocated VM exits abruptly while the server and a sibling guest remain alive
- **THEN** within five seconds the worker and native owner are gone, the original private disk, socket, log and directory are released, and a replacement can be admitted
- **AND** the sibling executes its next command and shared image and identity data remain usable

#### Scenario: Directory name reused

- **WHEN** the former state path names a different directory before fallback cleanup
- **THEN** the replacement and its contents survive, and fallback acts only on state proven to belong to the reaped worker

#### Scenario: Ordinary exit or incomplete handoff

- **WHEN** the worker has already cleaned up, or the parent lacks a verified state reference
- **THEN** normal teardown is idempotent and the parent never recursively removes an unverified pathname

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

### Requirement: Connection state has a live cleanup owner from creation

Every named per-connection directory, serial log, socket and disk SHALL have an owner capable of cleanup on parent loss from the moment the name is created. Parent loss during launch SHALL release owned resources within five seconds without a restart.

#### Scenario: Parent loss before the worker exists

- **WHEN** the parent exits after accepting a connection but before the worker starts
- **THEN** the attempt leaves no named connection state or native VM

#### Scenario: Parent loss during handoff

- **WHEN** the worker has created private state but the parent has not received its startup information when the parent exits
- **THEN** the worker exits and removes its own state within five seconds while an independent guest remains usable

#### Scenario: Failure and client cancellation

- **WHEN** worker creation fails, handoff is incomplete, or the client disconnects before relay
- **THEN** the live server releases the slot and reports the available cause while the next admitted connection can use the slot

#### Scenario: Ready guest

- **WHEN** startup completes and later the client disconnects or the server shuts down
- **THEN** the normal relay, bounded diagnostic reporting and cleanup of the affected guest continue to work

### Requirement: Default configuration discovery preserves filesystem causes

Default configuration lookup SHALL retain supported filename precedence and identify whether discovery, opening or parsing failed. An inaccessible candidate or directory SHALL produce a failing diagnostic before image preparation or listener startup.

#### Scenario: Directory cannot be searched

- **WHEN** an unprivileged service uses its default configuration location and the directory cannot be traversed
- **THEN** the process exits unsuccessfully with the affected path and permission cause

#### Scenario: Higher-priority candidate is unreadable

- **WHEN** two default candidates exist and the higher-priority candidate cannot be read
- **THEN** the process reports that candidate and its read cause and exits before considering a lower-priority configuration

#### Scenario: Default is genuinely absent

- **WHEN** every supported candidate is absent in an accessible directory
- **THEN** the process identifies the missing default configuration and exits unsuccessfully

#### Scenario: Priority and parse diagnostics

- **WHEN** multiple candidates exist and the first in the supported order is valid or malformed
- **THEN** the service loads that candidate when valid and reports its path and available parser detail when malformed

#### Scenario: Explicit path and worker entry point

- **WHEN** the operator selects an explicit configuration or the service starts its private worker
- **THEN** explicit selection bypasses default discovery, and the worker still starts without independently loading service configuration

### Requirement: Cancellable private disk preparation

On both backends, formatting a new guest's private ext4 disk SHALL honor the worker lifetime context. The worker SHALL retain responsibility for cleaning up partial disks.

#### Scenario: Disconnect during formatting

- **WHEN** the client disconnects after formatting begins
- **THEN** the worker stops formatting at the next cancellation-aware I/O boundary, removes its private state, and releases its admission slot

### Requirement: Temporary listener failure preserves active guests

The server SHALL keep admitted guests alive during recoverable accept failures, back off between retries, resume admission after recovery, and interrupt retries when the service stops.

#### Scenario: Transient exhaustion

- **WHEN** an active worker exists and accepting another client temporarily exhausts file descriptors
- **THEN** the worker keeps its state and the listener admits another connection after recovery

#### Scenario: Terminal failure and shutdown

- **WHEN** the listener returns a permanent error or the service is cancelled during retry
- **THEN** the server returns the permanent cause or completes normal shutdown and reaps its workers

### Requirement: Linux pending TCP errors preserve established sessions

On Linux the service SHALL retry the TCP pending network errors documented by accept(2), keep established guests running, and resume admission after recovery.

#### Scenario: Connection-specific failure

- **WHEN** a connection is already active and a queued connection reports host unreachable
- **THEN** the first connection continues and a later connection can be admitted

#### Scenario: Permanent failure

- **WHEN** the listening descriptor is invalid
- **THEN** serving ends with the underlying error and releases its workers

### Requirement: Guest SSH readiness tolerates delayed banners

Readiness SHALL allow a responsive but delayed SSH identification to complete within the configured boot budget, preserve its bytes for the client, and stop on worker exit or cancellation.

#### Scenario: Delayed identification

- **WHEN** each connection receives its SSH identification after 350 ms and the boot budget is two seconds
- **THEN** the relay receives the complete identification within the budget

#### Scenario: Cancellation during a silent probe

- **WHEN** the worker exits or the boot context is canceled while the socket is silent
- **THEN** the waiter returns the matching cause promptly

#### Scenario: Unready endpoint

- **WHEN** the endpoint closes before sending an identification or remains silent through the boot deadline
- **THEN** an early close permits retry and the overall deadline releases the attempt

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
