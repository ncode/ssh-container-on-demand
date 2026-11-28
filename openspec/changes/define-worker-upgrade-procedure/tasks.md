## 1. Implementation and acceptance

- [x] 1.1 Document the required stop, replace, restart and verification sequence in the operator guide.
- [x] 1.2 Verify the instructions address both upgrades and rollbacks, active sessions and host-key continuity.

## Verification

Checked the documented sequence against worker launch by installed pathname, graceful shutdown waiting for active workers, and canonical host-key reuse. The procedure covers both deployment directions and verifies a real command after restart.
