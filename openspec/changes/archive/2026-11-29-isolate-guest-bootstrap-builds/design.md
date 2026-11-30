## Context

The Makefile writes all guest architectures to one asset before a separate Go build embeds it. BINARY separates host outputs but does not select or protect the intermediate guest. The missing-bootstrap control currently hides that asset in a build overlay.

## Goals / Non-Goals

Support overlapping builds in a single checkout with distinct final output paths. Keep ordinary unit builds from a clean tree, the existing Make targets and the macOS entitlement check usable.

## Decisions

1. Stage each release build’s guest in an invocation-owned directory, then pass that exact file to the host embed step. Feed a supported build overlay anchored to an existing embeddable file, or use target-specific embedded paths if the minimum Go toolchain cannot overlay an embed input. Prove the chosen mechanism on a clean checkout. A lock confined to the guest compiler would still leave the embed step exposed.

2. Bind the requested host target, guest ELF machine and Linux guest OS throughout the build. Keep the packaged bytes stable until the host build finishes. Sign the finished Darwin artifact after embedding. Preserve the standalone guest-bootstrap target and document its output if that target uses a different staging path.

3. Verify the finished service offline without executing a foreign binary. For example, match the full independently identified guest ELF bytes in each host artifact, checking ELF class/machine on those bytes and the host target on the outer executable. Check that substituting the other architecture fails this verification. A check of the staging path or the host header alone misses the reviewed race.

## Risks / Trade-offs

A lucky scheduler can hide a shared-path race. Synchronize the test at the point where both guest inputs are prepared and either host may start embedding. Use separate final paths and an isolated checkout. Cover failed builds so their cleanup cannot remove another job’s input.
