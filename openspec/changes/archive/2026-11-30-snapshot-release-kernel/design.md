## Context

Release verification hashes a path before building. The acceptance harness opens the path again, so a fixture update during the build can substitute different bytes.

## Decisions

Place the copy in a unique temporary directory. Quote fixture paths, forward the private path through the nested make invocation, and clean up after success or failure. A changing source either yields the approved digest or fails verification. Ordinary test-vm runs keep their supplied path.

## Verification

- When the source pathname is atomically replaced after verification, verify that the harness reads the original verified bytes from a private snapshot.
- When the copy does not match the expected digest, verify that the target fails before building and removes the snapshot.
- When the nested acceptance target fails, verify that the release target returns failure and cleans its private copy.
