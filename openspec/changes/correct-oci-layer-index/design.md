## Context

mergeImageLayer keeps a per-layer set of additions and deletions plus a merged path map. It indexes explicit headers. The archive writer later enforces a 1 GiB output limit. Cache generation v2 already contains results produced by this algorithm.

## Goals / Non-Goals

Preserve the final directory tree and hard-link identity while bounding host-side metadata. Keep the existing payload streaming, output cap, digest verification and atomic cache publication.

## Decisions

1. Keep the current confinement policy for relative links. An unrepresentable link is an image preparation error naming the layer and path. Never follow image links on the host. An accepted file-to-link replacement detaches only that name from the original inode. Absolute guest links and supported relative links retain their link text.
2. Record missing ancestor directories when applying additions, with the guest's existing implicit-directory defaults (root ownership and mode 0755). Preserve explicit directory metadata and apply same-layer explicit headers independent of tar order. A child whiteout removes only that child's subtree. An opaque directory survives removal of its lower children. A whiteout of the directory itself or replacement by a file removes its old descendants.
3. Charge metadata before retaining it. Budget both entry count and variable-size bytes, including header names, link targets, retained extended metadata, whiteouts, synthetic parents and aliases. Cover transient overlap of the accumulated tree and current layer, hard-link resolution and export scratch maps. Use checked arithmetic, discard unused metadata when safe, and release charges when storage is released. Include fixed per-entry overhead conservatively. Set documented production limits using the existing dense fixture and representative supported images. Tests inject small limits and check each boundary without a memory-pressure test.
4. Publish a fresh format generation beside v2. A rejected layer, exhausted budget or canceled export must leave no usable new entry. Concurrent exporters can select only a complete winner. Report the exceeded resource and limit. Document that previously accepted lossy images now need a corrected layer.

## Risks / Trade-offs

Explicit ancestors add cost to path-heavy images. Include them in budget measurements and verify implicit and explicit forms of the same tree behave alike. Derive sizing from the winning archive so boot admission and extraction see the same tree.

## Migration Plan

Rebuild from the digest on the first corrected cache lookup. Leave an active reader's old archive intact. Rollback selects the previous generation by its own key.
