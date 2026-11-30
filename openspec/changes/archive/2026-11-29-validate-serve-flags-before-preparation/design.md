## Context

An invalid maximum connection count or boot timeout can trigger registry authentication, image preparation and key creation before the service identifies the local configuration error.

## Decisions

Move the existing option checks to a shared validator. Invoke it at the start of serve and retain validation for direct server construction. Keep existing positive defaults, diagnostics and option precedence.

## Compatibility and verification

The CLI fails immediately on an invalid service flag. Successful startup still runs the existing kernel, backend, storage and identity checks. Verify CLI diagnostics and run the command and server tests.
