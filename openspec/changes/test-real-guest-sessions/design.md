## Context

The fast server test intentionally substitutes a worker executable. Only the production worker and kernel exercise Linux ownership, devpts, PID 1 and SSH channel behavior together.

## Goals / Non-Goals

Provide a single local entry point with actionable failures on Apple silicon. The default test suite remains usable without virtualization. The scope is correctness under normal use and teardown.

## Decisions

- Add a documented opt-in target such as `make test-vm`. Require an explicitly supplied compatible ARM64 kernel. Use a known Linux ARM64 OCI fixture with a shell, stable expected metadata and a nested PTY probe. An isolated fixture registry or preloaded local test inputs can make repeated runs deterministic. Keep the digest and expected file metadata together.
- Build through the Makefile. Exercise the production signed worker, host relay and embedded bootstrap. Provision fresh authentication keys, a test-owned host identity and isolated state. Verify the expected host key on the client. Use the same checks for ext4 and RAM, one guest at a time.
- Use one authenticated transport per case and separate session channels. Pipe a byte through an independently opened PTY pair. Observe process identity and termination from a sibling session, using bounded polling for observable transitions. Have a normally completing command return a known nonzero status. An SSH banner alone cannot establish any of these properties.
- Register cleanup before startup, bound fixture setup, boot, SSH requests and teardown, and check for release of the test’s own worker and disk. A failed assertion should identify the mode and step. Keep fixture credentials, keys, raw serial output and machine-specific paths out of checked-in evidence.

## Risks / Trade-offs

An optional hardware test can silently appear green if prerequisites are absent. Explicit invocation must fail with a useful prerequisite diagnostic. Keep the stand-in test fast and runnable without network access.

## Migration Plan

The harness can be developed against the current build. Enable each assertion with its production fix and run the complete suite after all four production changes land.
