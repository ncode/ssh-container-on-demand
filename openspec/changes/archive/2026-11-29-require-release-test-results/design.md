## Context

Go test can exit successfully when an inherited filter suppresses the entire native acceptance suite. A green release target then says nothing about guest boot.

## Decisions

Consume structured Go test events and match exact test names and package identity. Preserve the test diagnostics and the producer exit status. Count a pass only for the expected test, and fail closed when filters omit or skip a required case.

## Compatibility and verification

The native fixture checksum and image pin checks still precede the run. The ordinary Go suite remains usable without VM fixtures. Run packaging regressions and a pinned native VM release check.
