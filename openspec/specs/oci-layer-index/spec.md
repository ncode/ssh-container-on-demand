# oci-layer-index Specification

## Purpose
Preserve the final OCI filesystem across layer replacements while keeping preparation within a predictable memory budget.

## Requirements

### Requirement: A replacement applies completely or fails preparation

The exporter SHALL replace the lower name with the accepted upper entry. A link that violates the supported path policy SHALL fail preparation with the layer and path before cache publication.

#### Scenario: Representable replacement

- **WHEN** an upper layer replaces a regular file with a supported symlink and a separate hard link to the lower inode survives
- **THEN** the flattened name is the symlink with its specified target and the surviving alias retains its old contents and metadata

#### Scenario: Rejected replacement

- **WHEN** an upper layer replaces a lower regular file with a link outside the supported relative-target policy
- **THEN** image preparation fails, no corrected cache entry is published and existing readers retain their complete archives

### Requirement: Implicit directories have an independent lifetime

The exporter SHALL preserve a directory implied by descendant entries until an applicable change removes or replaces the directory. Explicit metadata SHALL take precedence over inferred defaults.

#### Scenario: Delete the last child

- **WHEN** the only file under an implicit directory is removed by an upper-layer whiteout
- **THEN** the final guest contains the empty directory with its implicit ownership and mode

#### Scenario: Opaque directory

- **WHEN** an upper layer makes a directory opaque and adds a new child
- **THEN** the directory survives with its same-layer additions and lower children are absent

#### Scenario: Remove the parent

- **WHEN** an upper layer removes the directory itself or replaces it with a regular file
- **THEN** the final tree has the requested state at that name and none of the old descendants

#### Scenario: Explicit header follows a descendant

- **WHEN** a layer includes explicit metadata for a directory after an entry for its child
- **THEN** the resulting directory has the explicitly supplied metadata

### Requirement: Layer metadata has finite preparation limits

The service SHALL enforce documented finite limits on the number and accounted memory cost of retained entries during layer merge and export, in addition to the flattened archive byte limit.

#### Scenario: Peak temporary metadata exceeds the limit

- **WHEN** a layer would exceed the entry or byte budget before a later whiteout reduces the final tree
- **THEN** preparation stops when the budget is crossed, identifies the limiting resource and releases temporary state

#### Scenario: Supported dense image

- **WHEN** a tree with hard links and implicit directories fits all documented limits
- **THEN** the export succeeds with the same contents and metadata across repeated runs

### Requirement: Corrected exports have a distinct cache generation

The service SHALL prepare or select a complete corrected generation for the selected digest, including when the previous exporter already cached that digest.

#### Scenario: Upgrade and concurrent prepare

- **WHEN** two new processes prepare the same digest while an older process reads its previous generation
- **THEN** both new readers receive a complete corrected archive and the older reader keeps its original archive

### Requirement: Interrupted OCI export staging is recoverable

On a subsequent writable cache preparation the service SHALL reclaim abandoned partial archives created by this staging protocol, including work for another digest. Active publishers, published archives and unrelated files SHALL be preserved.

#### Scenario: Interrupted before publication

- **WHEN** a cold exporter terminates during a payload write or after finishing the archive and before publication
- **THEN** a later writable preparation reclaims its abandoned staging bytes and readers can open only complete canonical archives

#### Scenario: Different digest and concurrent work

- **WHEN** a preparation starts for another digest while one staged export is abandoned and a second exporter is still writing
- **THEN** recovery reclaims the abandoned export while the active export can finish with its expected archive

#### Scenario: Interruption after publication

- **WHEN** the publisher dies after a complete canonical name becomes visible but before removing temporary state
- **THEN** recovery removes only its staging reference and a reader holding the published archive finishes successfully

#### Scenario: Legacy artifacts and read-only hits

- **WHEN** a complete image is opened from a read-only cache containing older or unrelated temporary entries
- **THEN** the warm read succeeds and the entries are preserved for separately identified offline maintenance

### Requirement: Shared export for concurrent preparation of the same digest

In a shared cache, a cold preparation SHALL wait for an active export of the same digest and reuse its published archive. Preparations of different digests SHALL remain independent. Waiting SHALL honor startup cancellation.

#### Scenario: Simultaneous cold starts

- **WHEN** a preparation opens the cache while another process is exporting the selected digest
- **THEN** the later preparation waits without starting an export, and uses the published archive once available

#### Scenario: Publisher stops before publishing

- **WHEN** the active exporter exits without a published archive
- **THEN** a waiting preparation may reclaim the abandoned stage and retry registration

### Requirement: Cached archive admission verifies tar termination

The service SHALL reject a cached flattened archive missing either of its two zero termination blocks at the end of the final entry, before accepting SSH connections in either storage mode.

#### Scenario: Truncated export

- **WHEN** a cached archive ends after a complete file, after its padding, or after only one termination block
- **THEN** both storage modes reject it before listening

#### Scenario: Complete export

- **WHEN** the exporter closes an empty archive or one with a partially filled final data block
- **THEN** both modes accept its complete tar framing

### Requirement: Final archive types are checked before publication

Image export SHALL reject surviving entry types that the guest cannot extract before writing or publishing a flattened archive. Earlier unsupported entries removed or replaced by later layers SHALL be permitted.

#### Scenario: Surviving unsupported node

- **WHEN** the final tree contains a FIFO or device node
- **THEN** preparation fails with the path and type and leaves no published or staging file

#### Scenario: Replaced unsupported node

- **WHEN** a later layer removes or replaces the last unsupported name with supported contents
- **THEN** the flattened archive can be prepared

#### Scenario: Previously cached node

- **WHEN** an existing archive contains an unsupported node
- **THEN** admission rejects the archive in either storage mode
