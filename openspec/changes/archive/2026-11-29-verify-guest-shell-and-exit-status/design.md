## Context

The non-PTY handler sets a one-second WaitDelay. Go can return ErrWaitDelay for a successful direct child whose descendants retain a pipe. The guest also examines the shell path before account provisioning and accepts any final symlink.

## Goals / Non-Goals

Make the wire-level exit status and the advertised readiness match what a login user can actually execute. Keep the existing authentication deadline, process-group cancellation and orphan reaper.

## Decisions

1. Preserve the direct child's observed normal exit status independently of bounded stdout/stderr drainage. Treat a drain-only timeout after a verified successful wait as success. Keep genuine wait, launch and transport failures observable. In waitSession, handle joined errors without suppressing an independent Waitid error just because ErrWaitDelay is present. Keep a single reaper for each direct child.
2. Preserve already-delivered output and allow a bounded interval to flush pending bytes. A background child retaining a pipe cannot extend the channel indefinitely. Channel-close cancellation must continue to affect only its foreground job. Exercise the retained-pipe case on non-PTY exec channels and retain normal PTY exit coverage.
3. After root finalization, mounts and account setup, probe the shell in the actual chroot with the same UID, GID, working directory and constrained environment as a session. A minimal noninteractive command verifies executable permissions, link resolution and the loader. Bound the probe and its descendants, discard untrusted output and report the stage and cause. Only the unprivileged child executes image-supplied code. Run this before the SSH service accepts a transport.

## Risks / Trade-offs

An image-supplied shell may stall. Bound this step within boot handling and route failure through PID 1 shutdown and the existing serial diagnostic. Include legitimate absolute and relative shell links and a shell whose target lacks execute access for the login account.
