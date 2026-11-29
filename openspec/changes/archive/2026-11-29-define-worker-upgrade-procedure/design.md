## Context

Replacing the installed service while it runs changes which private worker executable the old daemon invokes. A previous worker argument count and descriptor layout are incompatible with the current interface.

## Goals

Define a coordinated restart as the supported binary upgrade and rollback procedure. This is an operator contract because an already installed older daemon cannot be retrofitted with an executable descriptor.

## Decisions

Stop admission and wait for the old service and guests to exit before replacing the binary. Build to a separate output. Preserve configuration and the identity cache. On restart, use a pinned SSH login to check that the new daemon can launch a matching worker. Apply the same order on rollback.

## Verification

1. Document the required stop, replace, restart and verification sequence in the operator guide.
2. Verify the instructions address both upgrades and rollbacks, active sessions and host-key continuity.
