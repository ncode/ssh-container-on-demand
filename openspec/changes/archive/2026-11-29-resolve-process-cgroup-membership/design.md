## Context

`cgroupMemory` currently uses one whitespace-trimming reader for both scalar limits and path records. It evaluates every mount of the matching controller whose constructed directory exists. Directory existence proves neither exact membership nor ancestry.

## Goals / Non-Goals

Use the same resolver for initial admission and worker revalidation. The ceiling is the minimum of physical RAM and applicable hard limits visible from the caller’s namespace. Admission remains per VM.

## Decisions

1. Parse membership as records. Split at the first two field separators and consume the record terminator only. Preserve leading, interior and trailing pathname bytes. Decode the mount-table escape syntax for mount root and mount point separately. Keep whitespace normalization confined to scalar limits and controller lists.

2. Identify the memory hierarchy first, including v1 memory on a hybrid host. Match a membership to a mount root on complete path components. Use a full hierarchy view or an authoritative descendant mapping when available. Read visible ancestors through verified views of the same membership. An unrelated bind mount can contain a directory with the same suffix.

3. For namespace-relative candidates, establish membership independently of the candidate pathname. For example, a positive caller identity in the candidate’s membership data can disambiguate a delegated subtree, and directory identity can correlate aliases with an authoritative view. Account for namespace-visible process IDs and threaded groups. Inaccessible evidence or an empty listing is insufficient to prove a candidate is unrelated. When authoritative evidence already resolves the group, unrelated candidates need no probing.

4. Keep discovery outcome distinct from unlimited capacity. If the memory controller is genuinely absent, use physical RAM. If the controller governs the process but membership is ambiguous or a governing limit cannot be read, return a discovery error. Preserve byte minima, MiB rounding and the allocation/ceiling/source diagnostic.

## Risks / Trade-offs

Membership can move while files are read. Recheck membership if the observations conflict and fail closed if a bounded retry cannot resolve it. Test both mount-table orders so the first matching row cannot decide the result.
