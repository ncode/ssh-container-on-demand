## Why

Review findings 2, 4, 12, 14 at `26219d3`. Worker exit after readiness can leave a blocked TCP relay holding its slot. A failed acknowledgement can strand verified state. Checking a directory name and subsequently removing it can delete an empty replacement. The pre-spawn test attributes machine-wide directory changes to its own worker.

## What Changes

Observe worker exit through the relay, reclaim verified state after reaping, isolate final directory removal, and scope handoff assertions to the test owner.

## Capabilities

### Modified Capabilities

- `disposable-ssh-guests` — Worker exit interrupts active relays. Identity-safe state removal. Owner-scoped handoff acceptance.

## Impact

Exercise worker exit while the post-readiness relay is blocked and while a verified handoff is awaiting acknowledgement. Verify timely cleanup and slot reuse. Exercise empty and nonempty replacements at final removal. Preserve replacement identity and contents and release verified resources. Replace machine-wide directory comparisons with test-owned observations and exercise a concurrent unrelated guest or fixture.
