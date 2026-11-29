## Context

A file-descriptor shortage during Accept currently stops the server. Cleanup then destroys every active guest and its writable files.

## Goals

The server SHALL keep admitted guests alive during recoverable accept failures, back off between retries, resume admission after recovery, and interrupt retries when the service stops.

## Decisions

The listener owns retries. Keep workers attached to the service context so an accept failure does not cancel sibling sessions. The cap limits the admission delay after resources become available.

## Verification

- **Transient exhaustion.** When an active worker exists and accepting another client temporarily exhausts file descriptors, the worker keeps its state and the listener admits another connection after recovery.
- **Terminal failure and shutdown.** When the listener returns a permanent error or the service is cancelled during retry, the server returns the permanent cause or completes normal shutdown and reaps its workers.
