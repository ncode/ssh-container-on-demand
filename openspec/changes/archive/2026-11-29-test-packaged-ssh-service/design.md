## Context

The current test calls NewServer in the test process and writes its own CPIO archive. The service executable supplies only the worker. A packaging mistake can therefore leave every in-guest assertion green.

## Goals / Non-Goals

Exercise the same executable, config reader, image preparation, embedded guest and worker dispatch that an operator uses. Keep fast helper tests available for unit-level coverage.

## Decisions

1. Keep the documented Make target and its kernel/image inputs. Pass the absolute path to the build under test. Start that file as a subprocess with the public serve subcommand, an explicit fixture config and an ephemeral loopback listener. Read the selected address from its listening diagnostic. A separate readiness connection would consume a VM slot.
2. Use the existing OCI client and fixture layer to publish a digest-addressed test image to a temporary loopback registry. Production image resolution must fetch that image. Give the child a private home, cache and temporary directory appropriate to the OS. Seed only the test host identity in that cache and pin its public key in the client. This also allows the production exporter and formatter to participate.
3. Run the existing identity, permissions, PTY, sibling channel, orphan and exit-status assertions against the subprocess in both modes. Register shutdown before readiness polling. Bound startup, handshake, command execution and child reaping. Preserve stage, mode and exit code in failure output while keeping credentials private.
4. Build a negative-control executable in isolated build inputs with the bootstrap deliberately absent and the normal platform signing step on macOS. Run it with the same valid fixture and prove that the harness reports the packaging failure. A general timeout or an unrelated missing prerequisite cannot satisfy this check.

## Risks / Trade-offs

A shared cache or fixture can make the selected binary appear to work. Use a fresh cache for the packaging control. An assertion can interrupt an active client. Close the transport, stop the subprocess, wait with a deadline and inspect only test-owned state. Validate on Apple silicon and native Linux KVM and record which host architectures ran.
