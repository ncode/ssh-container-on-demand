## Why

Review findings 1, 5, 13 at `26219d3`. SSH exec can report success after truncating stdout or stderr when the peer stops reading. Shell and exec acknowledge before process startup, and a partial terminal resize loses the dimensions that were supplied.

## What Changes

Tie the request reply to actual process startup, own non-PTY output pipes and apply character and pixel dimensions independently.

## Capabilities

### Modified Capabilities

- `guest-ssh-sessions` — Truthful SSH process startup. Complete pipe output under flow control. Independent terminal dimensions.

## Impact

Test failed process startup, a successful retry or new channel, and direct zero/nonzero status. Preserve shell and exec in PTY and pipe modes. Exercise delayed stdout and stderr consumption after direct exit, inherited output pipes and closed channels. Compare the full byte streams. Test partial row, column and pixel updates before and after startup, preserving unspecified fields. Run packaged guest acceptance.
