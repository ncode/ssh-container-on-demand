## 1. Capture the pre-worker gap

- [x] 1.1 Add test-owned synchronization at acceptance before spawn, after worker directory creation and before handoff completion. Terminate only the serving fixture at each boundary. Track names, child identities and cleanup time.
- [x] 1.2 Exercise failed exec, a truncated startup response and client cancellation during handoff. Require the server to admit a fresh connection after each recoverable failure.

## 2. Move ownership into the worker

- [x] 2.1 Update the server, private worker command and substitutes to start from anonymous descriptors and watch for parent loss before allocating named state. Retain directory identity and immediate cleanup ownership.
- [x] 2.2 Return bounded startup information and serial diagnostics to the parent. Handle parent loss, partial messages, worker exit and deadline expiry. Close all descriptor ends on each path and preserve existing VM configuration and read-only boot-image inheritance.

## 3. Verify both native worker paths

- [x] 3.1 Update existing process observers for the revised private invocation in the same change. On Linux KVM and Apple silicon, verify boot, relay, failed initialization and abrupt loss at the new boundaries with a second service sharing the cache. Record remaining names and exit times against the five-second limit.

## Verification

The race and packaged suites passed on Apple silicon and Linux KVM. Deterministic fixtures interrupted the server before spawn, after directory creation and after a partial startup frame. The first left no new state name or child. At the other two boundaries the worker and its directory disappeared within 13 ms on Apple silicon and 12 ms on Linux, under the five-second deadline. A live independent guest sharing the canonical image answered after each boundary. Failed exec, truncated frames and client cancellation released the slot for a fresh relay. A replacement directory retained its contents. Both native backends booted RAM and ext4 guests, returned serial diagnostics after failed initialization and released native state after interrupted boot and relay.
