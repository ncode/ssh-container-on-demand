## 1. Exercise default-path discovery

- [x] 1.1 Extend command tests with an isolated default home and no explicit flag. Cover all candidates absent, two valid candidates in priority order, a malformed selected file, an unreadable existing file and a non-searchable directory.
- [x] 1.2 Capture a lower-priority valid candidate behind an inaccessible higher-priority candidate. Verify one diagnostic names the affected path and cause, the exit status is nonzero, and startup stops before registry or listener activity.

## 2. Preserve errors and selection semantics

- [x] 2.1 Implement default lookup using the library’s supported extension order and error-preserving filesystem operations. Pass the chosen path through the existing loader and keep missing, discovery, open and parse failures distinguishable.
- [x] 2.2 Rerun explicit-path diagnostics, default priority, supported symlinks, and worker startup with an invalid service configuration. Run actual access-denied cases unprivileged and deterministic error tests under elevated test runners.

CLI subprocesses under unprivileged accounts on Linux and macOS reproduced the permission failure and passed after the fix. A symlink loop covered a discovery failure even under elevated permissions. Tests also verified missing and malformed defaults, extension precedence, supported symlinks, directory candidates, explicit selection and the worker bypass. Both platforms passed the race suite, vet and packaged guest checks.
