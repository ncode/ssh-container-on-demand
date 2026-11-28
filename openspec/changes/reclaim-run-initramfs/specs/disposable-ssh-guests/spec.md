## ADDED Requirements

### Requirement: Key-bearing boot images follow their owners

The service SHALL reclaim per-run and per-worker copies of the key-bearing initramfs on normal shutdown, failed preparation, or abrupt loss of the serving process. Recovery SHALL also work with no active workers and without requiring a restart.

#### Scenario: Parent loss during preparation or idle service

- **WHEN** the parent exits abruptly after key material enters the archive, either during preparation or before any worker starts
- **THEN** no named key-bearing temporary archive survives that server

#### Scenario: Parent loss during boot or relay

- **WHEN** the server exits abruptly while a worker is opening the boot image or has an active SSH relay
- **THEN** its workers and private boot artifacts disappear within the existing bounded worker teardown interval

#### Scenario: Independent server and stable key

- **WHEN** two servers use the same stable cached host identity and one exits
- **THEN** the other can finish an active session and boot a new guest with the pinned host key, and the cached identity remains usable after restart

#### Scenario: Startup failure and normal shutdown

- **WHEN** a launch fails partway, or a server stops normally after serving multiple guests
- **THEN** all transient archive descriptors and named private copies owned by the failed launch or ended server are released
