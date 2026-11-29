## Why

Review findings 11 at `26219d3`. Replacing the installed service while it runs changes which private worker executable the old daemon invokes. A previous worker argument count and descriptor layout are incompatible with the current interface.

## What Changes

Define a coordinated restart as the supported binary upgrade and rollback procedure. This is an operator contract because an already installed older daemon cannot be retrofitted with an executable descriptor.

## Capabilities

### Modified Capabilities

- `release-build` — Coordinated binary replacement.

## Impact

Document the required stop, replace, restart and verification sequence in the operator guide. Verify the instructions address both upgrades and rollbacks, active sessions and host-key continuity.
