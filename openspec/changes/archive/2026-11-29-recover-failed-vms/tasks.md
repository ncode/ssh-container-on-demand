## 1. Tie spawned workers to the parent

- [x] 1.1 Pass a dedicated inherited read descriptor to each worker and close all unused pipe ends, including on failed spawn. Update the helper worker’s argument and descriptor expectations.
- [x] 1.2 Start parent-loss detection before preparing the private disk. Implement bounded stop and cleanup of the verified per-spawn directory on EOF, with a fallback for a stuck native operation.
- [x] 1.3 Use isolated subprocess fixtures to cover parent disappearance during startup and active relay, normal cancellation, simultaneous cleanup and preservation of a separate server’s state. Assert worker exit and disappearance of the private disk and socket.

## 2. End a failed guest boot

- [x] 2.1 Route fatal initialization and SSH startup results to PID 1, write the stage and cause to the available console, then power off. Preserve the diagnostic until the host has retrieved it.
- [x] 2.2 With a benign image lacking a shell and a deliberately generous boot timeout, verify early disconnect, an attributable error and slot reuse. Keep the existing timeout case for a guest that never signals readiness.

## 3. Return CLI configuration errors

- [x] 3.1 Change the config loader and pre-run hook to propagate wrapped errors to a single CLI reporting site. Keep explicit and default config selection and the hidden worker bypass.
- [x] 3.2 Test missing, malformed and unreadable configuration, successful startup with valid config, and hidden worker dispatch without config. Assert one actionable diagnostic and failure status for each invalid case.

The helper tests passed for inherited descriptors, abrupt parent loss and a simulated stuck worker. The signed CLI passed real parent-loss checks during startup and relay while a separate server stayed up. A guest without a shell powered off early with the serial diagnostic, and the only slot was reused. CLI subprocess tests distinguished missing, malformed and unreadable configuration and verified the worker configuration bypass. Open Code Review provided file selection for local review and excluded the changed README and test files.
