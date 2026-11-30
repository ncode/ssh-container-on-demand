## 1. Isolate compilation and embedding

- [x] 1.1 Map every bootstrap producer and consumer, including standalone builds, embed declarations and the missing-bootstrap control. Establish a clean-checkout check for the project’s minimum supported Go toolchain.
- [x] 1.2 Stage a private guest input through host embedding for each release invocation. Keep the requested target, output override, native Darwin signing and failure cleanup intact. Adapt the negative-control build to the new layout.

## 2. Verify finished packages under overlap

- [x] 2.1 Interleave two same-checkout builds for Linux amd64 and arm64 with distinct host outputs and a barrier between guest compilation and host embedding. Assert each final artifact contains the matching complete guest ELF using independently verified architecture and byte identity.
- [x] 2.2 Use a deliberately mismatched guest and the existing missing guest as negative controls. Interrupt one build while the peer is active and prove the peer output and a clean retry verify.
- [x] 2.3 Run native packaged guest checks on Linux KVM and Apple silicon, verify Darwin entitlements, and check normal unit builds from a tree without generated guest binaries. Document parallel release invocation and evidence.

Go 1.26.0 reproduced the mixed-package failure on the previous Makefile. With isolated inputs, both finished ELF files matched their independent guest builds after overlap and retry. A failed peer, missing guest and substituted guest were also checked. Native packaged guests passed on Apple silicon and Linux KVM. The Darwin entitlement and minimum-toolchain race suite passed, as did ordinary Linux tests from a clean source snapshot.
