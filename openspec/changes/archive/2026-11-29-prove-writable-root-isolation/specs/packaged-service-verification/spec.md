## Purpose

Prove per-connection guest isolation through the packaged service on the supported native backends.

## ADDED Requirements

### Requirement: Packaged tests demonstrate writable-root isolation across two live transports

Packaged acceptance SHALL verify the canonical one-guest-per-connection isolation scenario in ext4 and RAM modes using two independent authenticated transports to the same service and account.

#### Scenario: Sharing and isolation

- **WHEN** connection A writes a unique marker to its writable home while connection B remains authenticated
- **THEN** a new channel on A reads its exact contents and a new channel on B confirms that path is absent in its own writable home

#### Scenario: Independent writes and teardown

- **WHEN** B writes its own content at the same relative path while A remains connected
- **THEN** A and B each read the exact contents they wrote
- **AND** after A disconnects, a new channel on B can still read B’s contents
