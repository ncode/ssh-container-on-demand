## Why

The ext4 formatter probes the process temporary directory while workers allocate disks beneath a fixed state directory. Mount options and free space can differ.

## What Changes

The startup formatter SHALL allocate its anonymous probe under the same parent directory used to create worker state, independently of the process temporary directory.

## Capabilities

### Modified Capabilities

- `guest-root-filesystem` gains the requirement “Ext4 preflight uses the worker storage directory”.

## Impact

Disk-backed admission on macOS and Linux. RAM-backed roots and wire-format worker names remain compatible.
