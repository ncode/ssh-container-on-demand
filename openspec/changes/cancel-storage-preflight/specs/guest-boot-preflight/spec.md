## ADDED Requirements

### Requirement: Bounded public key acquisition

Startup SHALL promptly reject nonregular and oversized public-key inputs while accepting a valid supported regular file.

#### Scenario: The key path is a FIFO with no writer

- **WHEN** the key path is a FIFO with no writer
- **THEN** startup returns a public-key configuration error without waiting for a writer.

### Requirement: Cancellable storage admission

Service shutdown SHALL interrupt storage preparation and suppress readiness on canceled startup.

#### Scenario: Cancellation arrives during archive planning or ext4 probe formatting

- **WHEN** cancellation arrives during archive planning or ext4 probe formatting
- **THEN** preflight returns cancellation, releases temporary resources and does not announce a listener.
