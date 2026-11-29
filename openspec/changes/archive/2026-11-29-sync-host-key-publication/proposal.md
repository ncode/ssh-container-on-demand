## Why

A rename publishes a complete key to other processes before the filesystem has to persist its contents or directory entry. A host restart can lose an identity already presented to clients.

## What Changes

Sync candidate contents before promoting either a new or recovered candidate. Sync the cache directory before reporting publication success, including reuse when an earlier publisher could have stopped immediately after the rename.

## Capabilities

### Modified Capabilities

- `disposable-ssh-guests` gains the requirement “Durable host-key publication”.

## Impact

Preserve the existing no-replace rename and identity checks. A sync failure must surface as a startup error. Retain the selected identity for retry after a directory sync failure. Preserve read-only reuse of a preprovisioned cache.
