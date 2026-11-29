# Disposable SSH guests

## Purpose

Define isolation, admission and teardown for SSH guests on Apple silicon macOS and Linux KVM.

## Requirements

### Requirement: One disposable guest per admitted connection

The service SHALL boot one Linux guest matching the host architecture per admitted TCP connection. Channels on a single authenticated SSH transport SHALL share that guest. Each guest SHALL receive a private writable root and a read-only image archive.

#### Scenario: Separate connections get separate filesystems

- **WHEN** two admitted connections authenticate and the first writes a file in its home directory
- **THEN** a second channel on the first connection can read the file
- **AND** the second connection sees its own home directory without that file

### Requirement: Bounded admission and normal teardown

The service SHALL close excess connections at its configured guest limit. Disconnecting a client SHALL release its worker, private state and slot. Graceful shutdown SHALL finish reaping active workers before returning.

#### Scenario: Capacity becomes available after disconnect

- **GIVEN** all slots are occupied
- **WHEN** an additional client connects
- **THEN** the service closes that connection
- **AND** after an admitted client disconnects and cleanup finishes, a new connection can start a guest

#### Scenario: Graceful shutdown

- **WHEN** the service shuts down with an active guest
- **THEN** its worker exits and the private disk and socket are removed
- **AND** the shared image archive remains available

### Requirement: Non-root login in both storage modes

The service SHALL authenticate the configured username and public key inside the guest and run the shell with the configured non-root UID and primary GID. Both ext4-backed and RAM-backed guests SHALL support command execution and an initial SSH terminal.

#### Scenario: Authenticated command

- **WHEN** the configured user authenticates in either storage mode and requests a command
- **THEN** the command starts in the configured home directory as that user
- **AND** an SSH terminal request can allocate a guest terminal

### Requirement: Startup cancellation interrupts host-key coordination

A service waiting to create or recover its SSH identity SHALL honor startup cancellation while the publisher still holds its lock. A cancelled waiter SHALL preserve the publisher’s files and the stable identity.

#### Scenario: Cold or pending identity

- **WHEN** startup is cancelled during lock contention with an absent canonical key or a pending publication
- **THEN** the waiter exits promptly with a cancellation cause before listener startup and the holder can finish with the same identity

#### Scenario: Contention clears normally

- **WHEN** the active publisher finishes while another uncancelled startup is waiting
- **THEN** both use the winning canonical key and its fingerprint

#### Scenario: Read-only warm reuse

- **WHEN** a valid canonical key exists in a read-only cache and no pending publication requires recovery
- **THEN** startup reuses it without requiring a writable lock

### Requirement: Cold host-key publication is recoverable

First initialization SHALL publish exactly one service-created name for the active private host key. Concurrent starts, process interruption and subsequent rotation SHALL preserve the operator’s canonical identity and keep private bytes out of diagnostics.

#### Scenario: Interrupted before publication

- **WHEN** the first initializer exits while writing a candidate or after completing it but before publication
- **THEN** no partial canonical key is visible and the next start recovers or replaces the unpublished candidate and publishes one valid private key

#### Scenario: Interrupted immediately after publication

- **WHEN** the first initializer terminates immediately after the canonical name becomes visible
- **THEN** the key is complete and private, its pending name is absent immediately, and the next service presents the same fingerprint

#### Scenario: Concurrent cold starts

- **WHEN** two servers initialize the same empty cache concurrently and one is interrupted at a publication boundary
- **THEN** each successful server uses the same canonical identity and recovery preserves that identity

#### Scenario: Existing key and operator rotation

- **WHEN** a valid canonical key exists or the operator replaces it while servers using the old key are stopped
- **THEN** a fresh server uses the existing or replacement key and stale pending state cannot supersede it

#### Scenario: Unexpected cache entry

- **WHEN** a canonical file is malformed, has insecure permissions, or a pending path is an unexpected link or file type during recovery
- **THEN** the service fails safely with a diagnostic and preserves unrelated files and any existing canonical identity

### Requirement: Key-bearing boot images follow their owners

The service SHALL reclaim per-run and per-worker copies of the key-bearing initramfs on normal shutdown, failed preparation, or abrupt loss of the serving process. Recovery SHALL also work with no active workers and without requiring a restart.

#### Scenario: Parent loss during preparation or idle service

- **WHEN** the parent exits abruptly after key material enters the archive, either during preparation or before any worker starts
- **THEN** no named key-bearing temporary archive survives that server

#### Scenario: Parent loss during boot or relay

- **WHEN** the server exits abruptly while a worker is opening the boot image or has an active SSH relay
- **THEN** its workers and private boot artifacts disappear within the existing bounded worker teardown interval

#### Scenario: Independent server and stable key

- **WHEN** two servers use the same stable cached host identity and one exits
- **THEN** the other can finish an active session and boot a new guest with the pinned host key, and the cached identity remains usable after restart

#### Scenario: Startup failure and normal shutdown

- **WHEN** a launch fails partway, or a server stops normally after serving multiple guests
- **THEN** all transient archive descriptors and named private copies owned by the failed launch or ended server are released

### Requirement: A warm cache permits read-only reuse of the canonical host key

When a complete cached image and valid canonical host key are readable and the reserved pending name is absent, the service SHALL use the existing validated identity without requiring or attempting a cache write.

#### Scenario: First start with a provisioned identity

- **WHEN** an unprivileged service starts with a private read-only cache, a mode-0400 valid key, and no lock or pending file
- **THEN** a guest accepts a login pinned to the preprovisioned public fingerprint and the cache gains no entries

#### Scenario: Existing lock on read-only storage

- **WHEN** the same warm cache already contains a private lock from an earlier run
- **THEN** the service starts without opening it for writing and a restart presents the same fingerprint

#### Scenario: Recovery needs a write

- **WHEN** a candidate requires recovery in read-only storage or the canonical key is absent
- **THEN** startup fails with the relevant filesystem or recovery cause and preserves the entries for a later writable start

#### Scenario: Unexpected or unreadable entries

- **WHEN** an identity is invalid or insecure, a reserved pending entry is unexpected, or pending absence cannot be established
- **THEN** startup reports the failure and preserves the canonical identity and unrelated entries

### Requirement: Command status survives bounded output draining

On a non-PTY exec channel the service SHALL return the direct shell's normal exit status when a descendant retains stdout or stderr. Output draining SHALL finish within the configured internal bound and preserve output already delivered by the shell.

#### Scenario: Successful shell with inherited pipes

- **WHEN** a shell prints a marker and exits 0 while a short-lived background child keeps an output pipe open beyond the drain interval
- **THEN** the client receives the marker and status 0 before the child has to exit, with no drain-timeout diagnostic on stderr

#### Scenario: Nonzero shell and sibling channel

- **WHEN** the same command exits 23 while another channel is active
- **THEN** the client receives status 23 and the sibling can still execute a command

#### Scenario: Actual launch or wait failure

- **WHEN** the service cannot launch or obtain a normal result from the direct child
- **THEN** the channel reports failure and a drain timeout cannot turn the failure into success

### Requirement: A usable login shell precedes SSH readiness

In both storage modes the service SHALL establish that the configured login identity can execute the image shell within its private root before advertising SSH readiness.

#### Scenario: Usable link in the guest root

- **WHEN** the shell is an executable reached through an absolute or relative in-guest symlink and the account can traverse its directories
- **THEN** the guest authenticates and executes a command with the configured identity

#### Scenario: Unusable shell

- **WHEN** the shell link is dangling or cyclic, its loader is missing, or the configured UID lacks execute or traversal permission
- **THEN** the guest reports a shell initialization failure, ends boot before authentication and releases the admitted slot

#### Scenario: Unresponsive shell

- **WHEN** the unprivileged shell readiness check stalls
- **THEN** boot fails within a bounded interval, releases the VM and reports the failing stage

### Requirement: Worker exit interrupts active relays

A reaped worker SHALL release its verified state and admission slot within five seconds, including with a blocked client or failed acknowledgement.

#### Scenario: The worker exits while the relay cannot deliver to the client or immediately before acknowledgement

- **WHEN** the worker exits while the relay cannot deliver to the client or immediately before acknowledgement
- **THEN** the surviving server reclaims verified resources, admits another connection and preserves siblings.

### Requirement: Identity-safe state removal

Final cleanup SHALL remove only the captured directory it can verify, including when an empty replacement is installed.

#### Scenario: Another directory occupies the old name during final cleanup

- **WHEN** another directory occupies the old name during final cleanup
- **THEN** the replacement survives and cleanup never recursively modifies its contents.

### Requirement: Owner-scoped handoff acceptance

Pre-spawn verification SHALL attribute observations to the test service.

#### Scenario: An unrelated guest creates state during the pre-spawn check

- **WHEN** an unrelated guest creates state during the pre-spawn check
- **THEN** its activity does not change the result for the observed worker.

### Requirement: Verify relocated test-owned state

Native teardown assertions and fallback recovery SHALL inspect the pinned test-owned directory after process exit, including after relocation.

#### Scenario: A verified directory containing a private disk moves before teardown verification

- **WHEN** its original pathname disappears or identifies a different directory
- **THEN** the harness detects remaining original contents and recovers them through its held directory, preserving the unrelated directory and the original assertion failure.

### Requirement: Readiness proves command interpretation by the login shell

Before accepting SSH authentication in either storage mode, the guest SHALL execute a bounded probe through the configured login shell as the configured account and verify both its output and its exit status.

#### Scenario: Placeholder executable

- **WHEN** the image shell exits zero for every invocation without executing its arguments
- **THEN** the guest reports shell readiness failure, ends boot before authentication and releases the attempt

#### Scenario: Partial evidence

- **WHEN** a shell returns the expected status with incorrect output or prints the expected marker with the wrong status
- **THEN** the guest fails readiness and reports the shell initialization stage

#### Scenario: Usable shell

- **WHEN** a valid shell reached through a supported guest symlink executes the probe
- **THEN** the guest can authenticate and execute a subsequent command as the configured UID

#### Scenario: Stalled shell

- **WHEN** the shell probe exceeds the readiness deadline
- **THEN** the guest fails readiness and cleans up the probe and its descendants

### Requirement: Durable host-key publication

Before returning a newly published identity, the service SHALL flush the candidate and the directory entry using the platform filesystem synchronization operations. Concurrent starts and retries SHALL honor the publication boundary.

#### Scenario: New or recovered candidate

- **WHEN** a valid candidate is created or recovered for publication
- **THEN** the candidate is synchronized before promotion and the directory is synchronized before the identity is used

#### Scenario: Synchronization fails

- **WHEN** a file or directory flush fails
- **THEN** startup reports the cause and a later successful attempt can recover the same valid identity

#### Scenario: Read-only warm identity

- **WHEN** the service opens a fully provisioned private read-only cache
- **THEN** it can reuse the canonical fingerprint without mutating the cache
