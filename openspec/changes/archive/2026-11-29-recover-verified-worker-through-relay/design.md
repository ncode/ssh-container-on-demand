## Context

Worker exit after readiness can leave a blocked TCP relay holding its slot. A failed acknowledgement can strand verified state. Checking a directory name and subsequently removing it can delete an empty replacement. The pre-spawn test attributes machine-wide directory changes to its own worker.

## Goals

Observe worker exit through the relay, reclaim verified state after reaping, isolate final directory removal, and scope handoff assertions to the test owner.

## Decisions

Keep cancellation and worker exit separate during boot to preserve diagnostics. During relay wake both streams on worker exit. After reap, use the pinned directory even if the acknowledgement failed. Capture a directory entry into a private cleanup location before the final identity check and removal; restore a displaced entry without overwriting another generation. Verify evidence by process or owned directory, including before spawn.

## Verification

1. Exercise worker exit while the post-readiness relay is blocked and while a verified handoff is awaiting acknowledgement. Verify timely cleanup and slot reuse.
2. Exercise empty and nonempty replacements at final removal. Preserve replacement identity and contents and release verified resources.
3. Replace machine-wide directory comparisons with test-owned observations and exercise a concurrent unrelated guest or fixture.
