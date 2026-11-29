## 1. Build the opt-in fixture

- [x] 1.1 Add a documented test target with explicit kernel and image prerequisites. Give ordinary `go test` runs a hardware-independent path. Make an explicitly requested live run fail clearly if a required input is missing.
- [x] 1.2 Build the signed service via `make`. Set up isolated state and a deterministic ARM64 fixture with known file metadata, a shell and a PTY probe. Generate temporary credentials and pin the test host identity.
- [x] 1.3 Boot through the production worker and relay once for ext4 and once for RAM. Register bounded teardown before each launch and make error output identify the failed mode and step.

## 2. Assert behavior in the guest

- [x] 2.1 Assert the configured identity and writable home, numeric image ownership and sticky directory mode. Request an SSH PTY, allocate a nested pair and verify actual I/O.
- [x] 2.2 On a single transport, close one channel with a foreground command, verify its process is gone and execute another command on a sibling. Check an adopted child disappears after exit and a direct command returns its chosen status.
- [x] 2.3 After the four production proposals are applied, run both modes end to end. Exercise the harness failure path and confirm its worker, disk, sessions and temporary credentials are cleaned up. Run the ordinary helper-based suite separately.

The documented Make target passed on Apple silicon in ext4 and RAM. Missing inputs failed before building. A temporary overlay introduced a failing in-guest assertion and verified removal of the worker directory and fixture keys. The ordinary race suite stayed independent of the live test. OCR selected the Makefile for local review and excluded the README and test files by default. The harness and fixture were checked locally.

The same checked-in smoke target passed on native Linux x86-64 with Cloud Hypervisor and KVM. Linux ARM64 passed cross-compilation.
