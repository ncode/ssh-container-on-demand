## 1. Preserve the direct shell result

- [x] 1.1 Add regressions for normal exit 0 and 23 while a child holds stdout or stderr beyond the drain deadline. Assert output, bounded completion, sibling operation and a real failure case.
- [x] 1.2 Adjust wait/result handling to preserve a verified direct exit status across a drain-only timeout. Recheck EOF, channel-close cancellation, normal PTY status and PID 1 reaping.

## 2. Make readiness depend on a usable shell

- [x] 2.1 Move shell validation after account provisioning. Run a bounded unprivileged probe inside the session chroot and propagate its failure through PID 1 shutdown with a stage-specific diagnostic.
- [x] 2.2 Cover dangling and cyclic links, missing loader, permission denial, a stalled probe, and successful relative and absolute links. Confirm a failed guest never authenticates and the next connection gets the released slot.
- [x] 2.3 Run the packaged service with ext4 and RAM fixtures. Check the retained-output regression and the unusable shell through real SSH and host diagnostics.
