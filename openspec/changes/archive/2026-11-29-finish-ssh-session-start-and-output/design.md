## Context

SSH exec can report success after truncating stdout or stderr when the peer stops reading. Shell and exec acknowledge before process startup, and a partial terminal resize loses the dimensions that were supplied.

## Goals

Tie the request reply to actual process startup, own non-PTY output pipes and apply character and pixel dimensions independently.

## Decisions

Start the chrooted process before acknowledging success, preserve the ability to close the channel and send exit status after output. Keep stdout and stderr separate. Bound post-exit reads on inherited pipes, excluding time blocked on SSH credit; retain enough queued output for each pipe. Preserve direct exit codes, sibling isolation, and prompt cancellation. Merge partial window changes into the current kernel winsize.

## Verification

1. Test failed process startup, a successful retry or new channel, and direct zero/nonzero status. Preserve shell and exec in PTY and pipe modes.
2. Exercise delayed stdout and stderr consumption after direct exit, inherited output pipes and closed channels. Compare the full byte streams.
3. Test partial row, column and pixel updates before and after startup, preserving unspecified fields. Run packaged guest acceptance.
