## Context

`publishHostKey` takes a writable lock before reading the canonical identity. The earlier publication protocol already provides private-key validation, a stable per-cache lock, a reserved pending entry and atomic no-replace publication.

## Goals / Non-Goals

Support read-only operation for a fully provisioned cache. Reuse the existing ownership, regular-file, private-mode, symlink and key-format checks. Operator rotation remains an offline operation.

## Decisions

1. Read and validate the canonical identity through the existing safe reader. Check the exact reserved pending name without following links. Only a valid canonical key plus confirmed absence of that name qualifies for immediate reuse. This path requires neither lock creation nor a writable open of an existing lock.

2. For a missing key, pending recovery or uncertainty, preserve the appropriate filesystem error or enter the existing locked protocol. Reread state after acquiring the lock so a racing publisher’s winner is adopted. Preserve invalid canonical files and unexpected entries. Distinguish a genuine absence from an inaccessible path.

3. Exercise the behavior through `serve` with an already cached image, readable inputs and a separate writable runtime directory. Capture the expected public fingerprint before making storage read-only. The assertions need entry names, permissions and fingerprint only.

## Risks / Trade-offs

An optimization that ignores a pending symlink, partial key or read error would bypass recovery checks. Test each state separately, including a present lock on a read-only filesystem and retry after write access is restored.
