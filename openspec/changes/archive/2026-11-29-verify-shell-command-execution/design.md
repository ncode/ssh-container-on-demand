## Context

Guest bootstrap runs the probe after account provisioning and before starting the SSH child. The current no-op command makes an always-success executable indistinguishable from a functioning shell.

## Decisions

Use shell builtins to print a short exact marker and exit with a distinctive nonzero code. Check both bytes and the expected direct exit status. The expected status is a successful probe outcome only when the marker also matches.

Run through guestShell with the same credentials, chroot and working directory, under the existing three-second context and PID namespace. Capture bounded output, continue draining or terminate on excess output, and report the failing stage without logging arbitrary shell output.

## Risks and verification

The check establishes basic command interpretation. Avoid requiring a utility from the OCI image. Retain relative and absolute shell symlinks, loader and permissions checks and descendant cleanup on timeout.
