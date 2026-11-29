## 1. Implementation and acceptance

- [x] 1.1 Exercise worker exit while the post-readiness relay is blocked and while a verified handoff is awaiting acknowledgement. Verify timely cleanup and slot reuse.
- [x] 1.2 Exercise empty and nonempty replacements at final removal. Preserve replacement identity and contents and release verified resources.
- [x] 1.3 Replace machine-wide directory comparisons with test-owned observations and exercise a concurrent unrelated guest or fixture.
- [x] 1.4 Verify teardown and fallback recovery through the pinned original when its pathname moves or is occupied by a replacement. Preserve the replacement.

## Verification

The prior implementation failed the pre-acknowledgement exit, blocked-relay exit, relocated-state recovery and concurrent pre-spawn checks. The handoff tests now verify the replacement admission against the original five-second deadline. Both host platforms passed the lifecycle and relay race suites. Empty and nonempty replacements retained their original identity.
