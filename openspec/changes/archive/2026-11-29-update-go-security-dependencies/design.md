## Context

The Makefile cross-compiles the Linux ARM64 bootstrap, embeds it in the macOS executable and signs that executable. Source scans must use the build constraints of each entry point.

## Goals / Non-Goals

Ship the smallest dependency update verified in the audit. Build instructions and the module directive must agree about the supported compiler.

## Decisions

| Module | Current | Tested selection |
| --- | --- | --- |
| golang.org/x/crypto | v0.53.0 | v0.56.0 |
| github.com/klauspost/compress | v1.19.2 | v1.20.2 |
| gopkg.in/yaml.v2 | v2.2.4 | v2.2.8 |
| golang.org/x/net | v0.55.0 | v0.57.0 |
| golang.org/x/text | v0.38.0 | v0.41.0 |

Request the first three versions together and allow Go to select the last two transitively. A full dependency refresh would expand the compatibility test surface. Record Go 1.26.0 in the module and README. Exercise the declared minimum as well as the available development toolchain.

Use source-mode govulncheck on the macOS main package with cgo and on the Linux ARM64 guest bootstrap with cgo disabled. The stripped guest binary can produce broad symbol matches. Treat the six audited findings as the acceptance set and assess later advisories on their own call paths.

## Risks / Trade-offs

A host-only build can leave an old embedded bootstrap in the binary. Build through the Makefile from a clean checkout and verify SSH login with both storage modes.

## Migration Plan

Land the module files and build prerequisite together. Rebuild and sign the distributable. A rollback to the previous release restores its previous dependency exposure.
