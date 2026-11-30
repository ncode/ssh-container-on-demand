## Context

A named pipe supplied through discovery or an explicit config path can indefinitely block startup while waiting for a writer.

## Decisions

Keep format discovery order and path-qualified diagnostics. Follow symlinks to regular files, reject special files, and retain Viper format selection and environment behavior. Use platform-appropriate open flags so existing cross-target builds continue to compile.

## Verification

- When an explicit path or discovered candidate is a FIFO with no writer, verify that startup fails promptly with a configuration path diagnostic.
- When the selected name links to a regular configuration file, verify that the selected extension determines how its contents are decoded.
- When the selected file is absent or malformed, verify that startup reports the selected path and original cause.
