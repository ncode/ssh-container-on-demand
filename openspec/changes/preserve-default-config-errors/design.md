## Context

initConfig selects an explicit file directly. Default discovery passes the home directory and basename to Viper. In the pinned version, searchInPath iterates SupportedExts and drops errors from its existence check before returning a not-found result.

## Goals / Non-Goals

Preserve the public lookup order and the one-diagnostic CLI behavior. Keep configuration decoding, environment handling and the hidden worker’s configuration bypass in their current paths.

## Decisions

1. For the default basename, discover candidates in the pinned Viper SupportedExts order. Use filesystem operations that preserve PathError and its underlying cause. Continue on an absent candidate and preserve the existing treatment of directory candidates. Stop on a real discovery error, including denied directory traversal. A candidate found during discovery but removed or made unreadable before open should report the actual open error for that path.

2. Pass the selected path into the existing loader once. Keep valid supported symlinks and Viper parsing behavior. Report a missing default only after exhausting permitted candidates. Include a meaningful default selection in that message and the affected candidate path in read/parse errors. Avoid appending the same path twice.

3. Run CLI subprocess cases with an isolated home directory and no explicit flag, alongside the current explicit-path cases. Use an unprivileged subprocess for traversal and mode-bit failures. Where the runner cannot drop privileges, keep deterministic filesystem-error coverage and record which native permission case was exercised.

## Risks / Trade-offs

Silently falling through from an inaccessible higher-priority file can start the service with unintended settings. Test precedence with two valid candidates, then make the higher-priority candidate fail and verify startup stops.
