## 1. Bound authentication

- [x] 1.1 Apply the verified dependency update, then arm a per-transport guest timer and disarm it at successful signed authentication. Document the proposed 30-second grace period separately from `--boot-timeout`.
- [x] 1.2 Test expiration, unsuccessful authentication, timely success and an authenticated connection idle beyond the grace period. Verify an expired login frees the host slot and another client can connect.

## 2. Give processes a lifecycle owner

- [x] 2.1 Separate the SSH service child from PID 1’s wait loop. Verify one adopted child is reaped and a simultaneous direct command returns its exact exit status.
- [x] 2.2 Propagate channel closure to the foreground command in PTY and non-PTY paths. Bound termination and relay cleanup and preserve a still-open sibling channel.
- [x] 2.3 Cover close racing with natural exit, PTY foreground job control and non-PTY stdin EOF followed by output. Verify a terminated job is gone and no unrelated job is signaled.

## 3. Expose and exercise nested terminals

- [x] 3.1 Expose the existing devpts clone device inside the guest. Retain restrictive mount flags, slave ownership and SSH terminal resize behavior.
- [x] 3.2 As the configured non-root user, allocate a second PTY from inside a real SSH terminal and exchange data through the pair. Verify process cleanup and sibling-channel commands in both storage modes.

Verified the 30-second production timeout frees the only VM slot. Signed ext4 and RAM guests passed channel-close races, independent sibling commands, a separate foreground process group, stdin EOF, adopted child reaping, terminal resizing and nested PTY I/O. The authentication race test and target vets passed. Open Code Review provided file selection for local review and excluded README.md and sshauth_test.go, which were checked locally.
