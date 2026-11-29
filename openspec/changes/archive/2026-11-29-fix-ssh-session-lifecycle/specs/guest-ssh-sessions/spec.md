## Purpose

Bound the unauthenticated part of an SSH connection and give each guest terminal and foreground command a predictable lifetime.

## ADDED Requirements

### Requirement: Authentication has a finite deadline

The guest SSH endpoint SHALL allow 30 seconds from accepting its transport to successful authentication. Readiness, partial handshake progress and unsuccessful authentication SHALL NOT extend the deadline. The deadline SHALL be disarmed on successful authentication, including when the first session channel is opened later.

#### Scenario: Unfinished login releases capacity

- **WHEN** authentication is still incomplete at the deadline
- **THEN** the transport closes, and the host reaps that connection’s guest and makes its slot available

#### Scenario: Authenticated connection can idle

- **WHEN** a client authenticates within the deadline and waits longer than 30 seconds before opening its first channel
- **THEN** the client can still run a command on that connection

### Requirement: Foreground commands belong to their channel

Closing a session channel SHALL terminate and reap its foreground command and any foreground job it owns. The service SHALL preserve other channels on that transport, ordinary stdin EOF behavior, and the exit status of a command that completes normally.

#### Scenario: Close a single channel

- **WHEN** a client closes a channel with a foreground job while a sibling channel stays open
- **THEN** that job exits within a bounded cleanup interval and the sibling can still run commands, for PTY and non-PTY sessions

#### Scenario: Finish sending stdin

- **WHEN** a client finishes its input without closing its command channel
- **THEN** the command may finish processing, return output and deliver its own exit status

### Requirement: PID 1 reaps adopted children

Guest PID 1 SHALL collect the exit status of adopted children that finish while the VM is serving. Commands waited on by the SSH server SHALL still deliver their own exit status to the correct client.

#### Scenario: Orphan exits while a sibling command runs

- **WHEN** a short-lived background child is adopted and exits while another channel runs a command with a known exit status
- **THEN** the exited child disappears from the guest process table and the other channel receives the expected status

### Requirement: Login users can allocate a nested PTY

The configured non-root user SHALL be able to allocate and use a new pseudoterminal pair inside the chroot. SSH terminal allocation and window resizing SHALL continue to work.

#### Scenario: Allocate inside an SSH terminal

- **WHEN** a logged-in user opens the PTY allocator and opens the paired slave device
- **THEN** data can pass through the new pair and the original SSH terminal remains usable
