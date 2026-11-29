## Context

Linux can report a network failure on a queued connection through accept. Treating that failure as permanent tears down every admitted guest and discards its writable state.

## Decisions

Classify the wrapped syscall cause at the listener boundary. Recognize ENETDOWN, EPROTO, ENOPROTOOPT, EHOSTDOWN, ENONET, EHOSTUNREACH, EOPNOTSUPP and ENETUNREACH on Linux. Reuse the existing bounded, cancellable delay and its reset on successful admission.

## Compatibility and verification

The change affects host admission. Existing temporary-resource handling, permanent-error propagation and shutdown still apply on both supported platforms. Verify established-session survival, subsequent admission, and permanent failure on Linux.
