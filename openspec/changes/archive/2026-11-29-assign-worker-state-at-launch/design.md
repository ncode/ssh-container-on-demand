## Context

`Server.handle` currently creates a connection directory and serial file, opens a state descriptor and only then starts the worker. The worker watches a parent-lifetime pipe after entry. The parent’s deferred cleanup is the only owner before the worker starts.

## Goals / Non-Goals

Provide continuous ownership on abrupt server loss, including handoff. Preserve short Unix-socket paths, private permissions, inherited read-only initramfs and useful bounded serial diagnostics.

## Decisions

1. Create anonymous lifetime and startup communication descriptors before spawn. Move naming and creation of the private directory and serial log into the worker. Arm parent-loss observation before allocating state. Once allocated, retain the directory identity and register cleanup before publishing a readiness message or starting the backend.

2. Redesign the private worker invocation and its parent together. Use a bounded startup message to return the state location or an error. The worker sends the directory basename through a startup pipe and keeps its state alive while the parent opens the serial log. The parent acknowledges that open through the lifetime pipe. The same pipe continues to report parent loss before and after acknowledgement. The parent retains the readable serial descriptor for bounded diagnostics after unlink. Handle partial frames, startup EOF, cancellation and an already-dead parent. Update test helpers that infer state from worker arguments.

3. Derive the socket, private disk and hostname from the worker-owned allocation. Cleanup compares the captured identity before unlinking, closes inherited descriptors and waits for the worker on every parent-side error path. Preserve the boot deadline and the lifetime pipe across readiness and relay.

## Risks / Trade-offs

A handoff that waits for both peers to acknowledge before noticing EOF can strand the worker. Exercise kills before spawn, after directory creation and during the reply. Coordinate the native observer in `prove-native-allocation-and-reap-test-guests` with the finalized handoff.
