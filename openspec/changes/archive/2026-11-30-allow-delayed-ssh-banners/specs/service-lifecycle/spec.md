## ADDED Requirements

### Requirement: Guest SSH readiness tolerates delayed banners

Readiness SHALL allow a responsive but delayed SSH identification to complete within the configured boot budget, preserve its bytes for the client, and stop on worker exit or cancellation.

#### Scenario: Delayed identification

- **WHEN** each connection receives its SSH identification after 350 ms and the boot budget is two seconds
- **THEN** the relay receives the complete identification within the budget

#### Scenario: Cancellation during a silent probe

- **WHEN** the worker exits or the boot context is canceled while the socket is silent
- **THEN** the waiter returns the matching cause promptly

#### Scenario: Unready endpoint

- **WHEN** the endpoint closes before sending an identification or remains silent through the boot deadline
- **THEN** an early close permits retry and the overall deadline releases the attempt
