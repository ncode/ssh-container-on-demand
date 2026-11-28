## Context

`governingCgroups` maps membership and mount roots from procfs into candidate paths. A successful directory stat currently admits a direct candidate. The capacity calculation subsequently opens leaf and ancestor files by pathname. A second mount can supply one of those files, including a bind from a sibling on the same cgroup filesystem.

## Goals / Non-Goals

Preserve the current v1 memory hierarchy rules, v2 ancestor walk, physical RAM cap and membership-change retry. Apply the stronger identity check in the resolver shared by server and worker. CPU, soft memory limits and mount namespace administration are outside this change.

## Decisions

- Carry the mount ID, hierarchy root and expected group path from the caller's mountinfo for each candidate. For namespace-relative candidates retain positive membership evidence. A directory's existence, filesystem type or device number alone cannot distinguish a same-hierarchy sibling bind.
- Verify the mount of the opened object supplying each decision against its candidate mapping. Use the same opened object for verification and reading. Linux descriptor mount IDs, available through procfs fdinfo, are one implementation option. Apply equivalent checks to membership evidence, ancestor controls and the directory used to interpret a missing controller file. A pathname check followed by a separate open leaves a replacement window.
- Treat an obscured path as unavailable evidence. Consider other direct and namespace-relative aliases and retain the tightest applicable verified limit. A leaf-only alias cannot establish a known obscured ancestor limit. When no view supplies required evidence, propagate the discovery cause. Retain the physical-memory fallback for genuinely absent controllers.
- If the process moves or the mount evidence becomes inconsistent during discovery, retry a bounded number of times and fail discovery on continued instability. Each worker reads its own current state immediately before allocating native resources.

## Risks / Trade-offs

- Synthetic filesystem fixtures do not model bind-mount identity. Supply distinct identities in resolver tests and verify the production descriptor lookup in a disposable Linux mount namespace.
- Older or restricted Linux environments may deny access to identity information. Use another verifiable view when available and preserve the diagnostic when none is sufficient. An unresolved active limit must never silently turn into physical RAM.
