## ADDED Requirements

### Requirement: Governing memory limit of the launching task

The final Linux admission check SHALL use the cgroup memory ceiling inherited by the backend from its launching OS thread.

#### Scenario: The launching thread has a lower v1 limit than its thread-group leader

- **WHEN** the launching thread has a lower v1 limit than its thread-group leader
- **THEN** the worker rejects an excessive allocation before backend launch and accepts an exact fit.
