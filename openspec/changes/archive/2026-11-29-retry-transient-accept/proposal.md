## Why

A file-descriptor shortage during Accept currently stops the server. Cleanup then destroys every active guest and its writable files.

## What Changes

Retry temporary accept errors in the listener loop with exponential delay capped at one second. Reset the delay when accept succeeds and observe shutdown while waiting. Retain the existing teardown path for permanent failures.

## Capabilities

### Modified Capabilities

- `service-lifecycle` gains the requirement “Temporary listener failure preserves active guests”.

## Impact

The listener owns retries. Keep workers attached to the service context so an accept failure does not cancel sibling sessions. The cap limits the admission delay after resources become available.
