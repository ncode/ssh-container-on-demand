## 1. Implementation and acceptance

- [x] 1.1 Test failed process startup, a successful retry or new channel, and direct zero/nonzero status. Preserve shell and exec in PTY and pipe modes.
- [x] 1.2 Exercise delayed stdout and stderr consumption after direct exit, inherited output pipes and closed channels. Compare the full byte streams.
- [x] 1.3 Test partial row, column and pixel updates before and after startup, preserving unspecified fields. Run packaged guest acceptance.

## Verification

The prior package acknowledged every failed shell and exec launch and dropped the final four bytes from both flow-controlled streams. Packaged Apple Virtualization and Linux KVM sessions passed the byte-exact checks, direct zero and nonzero exit statuses, inherited pipes, failed startup and partial resizes in both storage modes. A closed pipe session preserved a working sibling. The Linux guest race suite passed.
