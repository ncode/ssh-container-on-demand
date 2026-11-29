## Why

An invalid maximum connection count or boot timeout can trigger registry authentication, image preparation and key creation before the service identifies the local configuration error.

## What Changes

The serve command SHALL reject nonpositive maximum connections and boot timeouts before opening the kernel, probing the backend, resolving an image or preparing guest credentials.

## Capabilities

### Modified Capabilities

- `guest-boot-preflight` gains the requirement “Invalid admission flags fail before preparation”.

## Impact

The CLI fails immediately on an invalid service flag. Successful startup still runs the existing kernel, backend, storage and identity checks.
