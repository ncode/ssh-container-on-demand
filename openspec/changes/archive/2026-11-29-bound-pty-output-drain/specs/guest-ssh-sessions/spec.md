## Purpose

Bound the unauthenticated part of an SSH connection and give each guest terminal and foreground command a predictable lifetime.

## ADDED Requirements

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
