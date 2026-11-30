## Why

Two builds in one checkout can overwrite the same embedded guest program between compilation and packaging. Both builds can succeed while one service contains a guest executable for the wrong architecture.

## What Changes

- Give each target build its own guest input through the host embedding step.
- Verify the architecture and identity of the bytes embedded in each finished service during an overlapping amd64 and arm64 build.

## Capabilities

### New Capabilities

- `release-build` — Adds target isolation and artifact verification to release builds. This additive requirement shares the capability introduced by the completed, unarchived `update-go-security-dependencies` proposal.

## Impact

Touches the Makefile, bootstrap asset selection and the package acceptance checks. Preserve the existing build targets, output override and Apple signing step.
