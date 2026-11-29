# guest-ssh-sessions Specification

## Purpose
Define SSH authentication, shell and command execution, terminal behavior, output delivery, and process cleanup inside each guest.

## Requirements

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

### Requirement: Final terminal bytes precede exit status under flow control

For a connected client that resumes consuming, a PTY channel SHALL deliver all terminal output queued at direct command exit, once and in order, before exit status and channel close. An idle descendant holding the slave SHALL retain the existing bounded drain behavior.

#### Scenario: Slow reader resumes

- **WHEN** the direct shell has exited with status 23 and the SSH writer waits longer than the existing one-second drain interval for window credit
- **THEN** once credit resumes the client receives the full expected byte sequence followed by status 23 and channel completion

#### Scenario: Idle slave holder

- **WHEN** the direct shell exits normally after its marker is delivered and an idle descendant keeps the slave open
- **THEN** the client receives the direct status within the existing bounded drain interval plus scheduling tolerance

#### Scenario: Channel closes during delivery

- **WHEN** a client closes a channel whose final bytes await credit
- **THEN** its read and write relays terminate within the existing cleanup bound, and a sibling channel remains usable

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

### Requirement: PTY commands complete after bounded terminal draining

For a connected client consuming output, the guest SHALL deliver the direct shell’s exit status after a bounded final PTY drain. Channel closure SHALL release that channel’s terminal relays and preserve sibling sessions.

#### Scenario: Retained slave after normal exit

- **WHEN** a PTY shell prints a marker, exits with status 0 or 23, and a surviving descendant retains the slave beyond the drain interval
- **THEN** the client receives the marker and the corresponding direct exit status before the descendant exits, and a sibling channel can run another command

#### Scenario: Channel closes during final drain

- **WHEN** the client closes its PTY channel after the shell has exited but while a descendant holds the slave
- **THEN** terminal relays for that channel finish within the teardown bound, and the same SSH connection remains usable

#### Scenario: Ordinary interactive completion

- **WHEN** a client supplies terminal input, changes window size and runs a command that writes final output then closes all slave descriptors
- **THEN** the guest processes input and resize, delivers the final output and returns the command’s status promptly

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

### Requirement: SSH clients receive direct termination signals

The guest SHALL report a direct child terminated by a signal through SSH exit-signal after pending command output, preserving stderr and the core-dump indication. Normal exits SHALL retain their numeric status.

#### Scenario: Signaled command

- **WHEN** a direct command terminates with SIGTERM on a pipe or PTY channel
- **THEN** the client receives TERM and the command's final output without a server-generated stderr line

#### Scenario: Numeric failure

- **WHEN** a command exits normally with status one
- **THEN** the client receives exit-status one and no exit-signal
