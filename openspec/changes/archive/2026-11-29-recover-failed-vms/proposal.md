## Why

A worker can survive abrupt loss of its serving process, keeping the VM and its disk alive. A fatal guest setup error currently leaves PID 1 sleeping, and the CLI reports malformed configuration as a missing file.

## What Changes

- Make each worker observe loss of its parent from startup through relay and discard its private state.
- Power off after an unrecoverable bootstrap failure and surface the cause before the boot timeout.
- Return configuration read and parse errors through the command’s error path.

## Capabilities

### New Capabilities

- `service-lifecycle` covers worker ownership, failed guest boot and operator-visible configuration diagnostics.

### Modified Capabilities

## Impact

Audit findings 6 and 9. Affects the host server, hidden worker command, guest PID 1 and CLI configuration hook. The parent-loss test and fatal-boot test have separate acceptance criteria.
