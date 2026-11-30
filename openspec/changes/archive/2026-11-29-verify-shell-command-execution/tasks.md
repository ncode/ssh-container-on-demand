## 1. Exercise shell behavior

- [x] 1.1 Use isolated packaged images containing an always-success executable, a wrong-marker shell and a wrong-status shell. Assert a shell-stage diagnostic, failed authentication and slot release in both storage modes.
- [x] 1.2 Retain positive fixtures for relative and absolute shell links and negative fixtures for missing loader, denied execution and timeout.

## 2. Require an observable probe result

- [x] 2.1 Execute the marker-and-status probe as the configured account. Bound output capture, retain the timeout and ensure all probe descendants are reaped.
- [x] 2.2 Run packaged readiness tests in RAM and ext4 modes. Record a genuine authenticated command result on positive controls and prove a failed guest cannot consume the next slot.

## Verification

Before the fix the always-success and wrong-status shells authenticated. On Apple silicon and Linux KVM, both RAM and ext4 now reject all invalid fixtures, report the shell stage, and reach that stage again on a second connection to the single-slot service. Both symlink controls authenticated and returned UID 1000. The excess-output fixture returned the expected prefix and exit status but failed the exact byte comparison. The stalled shell waited on a child and hit the probe deadline.
