## ADDED Requirements

### Requirement: Coordinated binary replacement

The operator guide SHALL define upgrade and rollback ordering for services that re-execute workers from the installed path.

#### Scenario: An operator deploys a binary with a different private worker protocol

- **WHEN** an operator deploys a binary with a different private worker protocol
- **THEN** the old service and workers have exited before replacement, and the restarted service authenticates a smoke connection with the existing host identity.
