## 1. Cover both blocked and healthy relays

- [x] 1.1 Exercise the real accepted TCP socket with a controllable guest endpoint. Synchronize on a blocked forward write and pending reverse read. Show that orderly peer shutdown and reset with unread input each leave the current relay pending beyond the teardown bound.
- [x] 1.2 Hold a healthy transport idle and pause a live guest reader beyond that same bound. Resume it and compare the full ordered payload, including bytes buffered during boot. Keep deadlines on the test harness to bound failure.

## 2. Connect transport loss to worker teardown

- [x] 2.1 Observe terminal socket events on Linux and macOS without consuming client bytes. Cover a close during the boot-buffer handoff and ensure both directions of the relay unblock.
- [x] 2.2 Run the ordinary guest EOF, client disconnect and shutdown paths repeatedly under the Go race detector. Check that relay goroutines, observers and descriptors exit, including when shutdown coincides with disconnect.

## 3. Verify capacity recovery through the packaged service

- [x] 3.1 On Linux KVM and Apple silicon macOS, fill the server's guest slots and confirm one more connection is refused. Keep one authenticated transport idle while the affected guest is disconnected. Use the existing native-allocation probes to identify that guest.
- [x] 3.2 Measure from observable peer loss to worker reaping, native release, private-state removal and slot availability. Require all four within five seconds and confirm that a replacement authenticates and the original healthy transport executes a command. Record timings and the controlled relay test results separately.

## Verification

Controlled socket tests caught blocked teardown on orderly close, reset, handoff and service-side close before the fix. The final tests passed three successive race-enabled runs on Linux and macOS, including partial delivery, a resumed reader and a healthy idle socket. The full race suite passed on each host. In the packaged two-slot test, the service refused an excess connection, reaped the identified native guest and private state in 21 ms on Linux KVM and 11 ms on macOS, and returned the replacement guest banner in 323 ms and 420 ms respectively. The replacement authenticated and the sibling transport executed its next command.
