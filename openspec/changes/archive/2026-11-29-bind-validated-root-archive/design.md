## Context

Both native backends reopen a cache pathname after admission validated an earlier inode. Eviction prevents new logins and atomic replacement changes the selected filesystem.

## Goals

Keep one read-only regular archive open for the full service generation and pass it to every worker and native backend.

## Decisions

Open and stat the same archive used for planning. Tar readers must use independent offsets. Extend the private descriptor handoff on Linux and Darwin; retain the reference until backend acquisition. Subsequent service starts select the cache contents anew.

## Verification

1. Change size checks, both planners, server lifetime and both worker backends to consume the same selected file. Update all private handoff callers.
2. Exercise concurrent packaged admissions after replacement and unlink; verify the selected archive remains usable, and a fresh service validates its own selection.
