## Why

A named pipe supplied through discovery or an explicit config path can indefinitely block startup while waiting for a writer.

## What Changes

The service SHALL open its selected configuration without blocking on a FIFO, require a regular file, and parse from the same verified descriptor.

## Capabilities

### Modified Capabilities

- `service-lifecycle` gains the requirement “Configuration is read from one verified regular file”.

## Impact

CLI configuration intake. Hidden workers keep bypassing configuration. The supported configuration filenames and formats are preserved.
