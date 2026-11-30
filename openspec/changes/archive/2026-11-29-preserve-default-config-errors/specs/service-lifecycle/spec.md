## Purpose

Release per-connection resources when their owner disappears and give an operator the cause of configuration or guest startup failures.

## ADDED Requirements

### Requirement: Default configuration discovery preserves filesystem causes

Default configuration lookup SHALL retain supported filename precedence and identify whether discovery, opening or parsing failed. An inaccessible candidate or directory SHALL produce a failing diagnostic before image preparation or listener startup.

#### Scenario: Directory cannot be searched

- **WHEN** an unprivileged service uses its default configuration location and the directory cannot be traversed
- **THEN** the process exits unsuccessfully with the affected path and permission cause

#### Scenario: Higher-priority candidate is unreadable

- **WHEN** two default candidates exist and the higher-priority candidate cannot be read
- **THEN** the process reports that candidate and its read cause and exits before considering a lower-priority configuration

#### Scenario: Default is genuinely absent

- **WHEN** every supported candidate is absent in an accessible directory
- **THEN** the process identifies the missing default configuration and exits unsuccessfully

#### Scenario: Priority and parse diagnostics

- **WHEN** multiple candidates exist and the first in the supported order is valid or malformed
- **THEN** the service loads that candidate when valid and reports its path and available parser detail when malformed

#### Scenario: Explicit path and worker entry point

- **WHEN** the operator selects an explicit configuration or the service starts its private worker
- **THEN** explicit selection bypasses default discovery, and the worker still starts without independently loading service configuration
