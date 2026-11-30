## Purpose

Preserve the final OCI filesystem across layer replacements while keeping preparation within a predictable memory budget.

## ADDED Requirements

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
