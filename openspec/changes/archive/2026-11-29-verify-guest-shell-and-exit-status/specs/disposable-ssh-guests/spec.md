## ADDED Requirements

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
