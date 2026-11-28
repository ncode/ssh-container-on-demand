## Purpose

Verify ext4 capacity during startup while bounding the lifetime of temporary storage.

## ADDED Requirements

### Requirement: Ext4 preflight releases probe blocks on process exit

The capacity probe SHALL release its allocated storage when the formatter process exits, including abrupt termination during or after formatting. Probe cleanup SHALL preserve concurrent probes and private worker disks.

#### Scenario: Interruption after allocation

- **WHEN** the startup process exits abruptly while an ext4 probe has allocated metadata blocks
- **THEN** the probe’s blocks are reclaimable on process exit without a service restart and no populated named probe remains

#### Scenario: Successful or failed formatting

- **WHEN** preflight completes or returns a formatting or capacity error
- **THEN** all probe handles are closed, the original result is preserved and a subsequent admission can run

#### Scenario: Concurrent probes

- **WHEN** one startup exits while another still verifies its own geometry
- **THEN** the surviving probe completes and its measured capacity remains correct
