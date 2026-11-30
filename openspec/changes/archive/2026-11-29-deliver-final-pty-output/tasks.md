## 1. Establish final-output ordering

- [x] 1.1 Use a flow-controlled test channel with deterministic credit and direct-child-exit signals. Hold credit beyond the current timer, resume reads, compare every byte and verify direct status 0 and 23.
- [x] 1.2 Cover normal EOF, a descendant holding an idle slave, a continuously writing descendant, and explicit channel close while output delivery is blocked.

## 2. Separate terminal draining from channel delivery

- [x] 2.1 Track the bounded amount already read or queued at direct exit. Apply the idle-slave timeout only to terminal-side waiting. Deliver the final bytes before status and close.
- [x] 2.2 Ensure explicit closure releases blocked reads and writes and joins the relays. Repeat under the race detector and verify a sibling command succeeds.
- [x] 2.3 Run packaged slow-reader and retained-slave cases with both storage modes. Check exact bytes in raw mode and terminal-transformed bytes in cooked mode.

## Verification

With receive credit withheld until 1.2 seconds after the direct shell exited, the baseline returned exactly the 2 MiB window and lost its remaining bytes. The revised relay passed raw and cooked byte comparisons and preserved direct exit codes 0 and 23 in both storage modes on Apple silicon and Linux KVM. Closing a credit-starved channel preserved the sibling. Idle and continuously writing descendants passed the teardown bound.

A Linux race test independently gates channel writes, observes direct-child reaping, and verifies delivery or explicit closure. Ten repetitions passed. The implementation keeps one 32 KiB chunk in flight and bounds subsequent terminal reads by 64 KiB and one second of terminal read time.
