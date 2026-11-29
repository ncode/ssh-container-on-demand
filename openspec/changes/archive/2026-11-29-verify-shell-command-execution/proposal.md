## Why

Review finding 2 at `8088bbe`. The shell readiness probe accepts any executable that exits zero. Both storage modes have authenticated a guest whose shell ignored its command arguments.

## What Changes

- Require an observable command result under the login account before advertising SSH readiness.
- Keep the existing bounded probe and propagate its failure through guest shutdown, diagnostics and slot release.

## Capabilities

### Modified Capabilities

- `disposable-ssh-guests` — Require an observable command result under the login account before advertising SSH readiness.

## Impact

Guest bootstrap, shell-readiness fixtures and packaged SSH tests.
