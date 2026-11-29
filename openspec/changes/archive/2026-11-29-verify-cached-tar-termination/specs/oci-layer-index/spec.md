## ADDED Requirements

### Requirement: Cached archive admission verifies tar termination

The service SHALL reject a cached flattened archive missing either of its two zero termination blocks at the end of the final entry, before accepting SSH connections in either storage mode.

#### Scenario: Truncated export

- **WHEN** a cached archive ends after a complete file, after its padding, or after only one termination block
- **THEN** both storage modes reject it before listening

#### Scenario: Complete export

- **WHEN** the exporter closes an empty archive or one with a partially filled final data block
- **THEN** both modes accept its complete tar framing
