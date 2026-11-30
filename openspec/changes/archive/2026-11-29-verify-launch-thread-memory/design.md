## Context

A cgroup v1 launcher thread may belong to a different memory hierarchy leaf from its process leader. The last capacity check presently reads leader membership.

## Goals

Use the locked launching thread as the membership authority for Linux backend admission, including alias verification.

## Decisions

Read thread-specific membership and use the corresponding TID for v1 task-list checks. Keep cgroup v2 whole-process semantics, mount identity checks, migration retries, namespace handling and the no-cgroup control. Anchor the acquisition across the final fork on one OS thread.

## Verification

1. Cover distinct leader and launcher limits, including restricted aliases and exact fits. Preserve v2 and no-controller behavior.
2. Run Linux membership and packaged launch-admission checks; verify the final path uses the launching thread through backend start.
