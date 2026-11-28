## Why

Review findings 10 at `26219d3`. A cgroup v1 launcher thread may belong to a different memory hierarchy leaf from its process leader. The last capacity check presently reads leader membership.

## What Changes

Use the locked launching thread as the membership authority for Linux backend admission, including alias verification.

## Capabilities

### Modified Capabilities

- `guest-boot-preflight` — Governing memory limit of the launching task.

## Impact

Cover distinct leader and launcher limits, including restricted aliases and exact fits. Preserve v2 and no-controller behavior. Run Linux membership and packaged launch-admission checks; verify the final path uses the launching thread through backend start.
