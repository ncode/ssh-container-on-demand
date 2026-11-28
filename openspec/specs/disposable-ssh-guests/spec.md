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
