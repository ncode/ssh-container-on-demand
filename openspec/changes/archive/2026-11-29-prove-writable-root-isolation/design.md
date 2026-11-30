## Context

The canonical disposable-ssh-guests contract requires a shared root across channels and independent roots across connections. The packaged harness already launches a two-slot service and can authenticate both clients.

## Decisions

Add a focused real-guest subtest for each storage mode using one service, one image, one account and two simultaneously live transports. Within A open separate channels for writing and reading. Use a fresh relative pathname under the writable home and compare exact distinct contents.

Check B’s absence result with a command that first establishes its working directory and ability to write. Write a different marker at the same path on B and verify both values. Close A, recheck B, then close B and allow normal teardown assertions to run.

## Risks and verification

Connection retries or a failed remote command could mimic isolation. Assert authentication, command exit status and expected output for each observation. Use existing package and native test fixtures so this scenario runs through the usual release entry point.
