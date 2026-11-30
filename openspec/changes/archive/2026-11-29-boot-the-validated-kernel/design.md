## Context

KernelPath validates an opened file and returns a pathname. RAM planning reopens that name for page size. Linux and macOS later pass a kernel path to different boot APIs.

## Decisions

Choose startup-time selection. Retain a read-only reference to the opened regular file, derive page-size data from it, and give each worker a reference to the same artifact. Use independent positional reads for concurrent validation. Keep it available until the native backend has acquired it.

Extend the private worker descriptor contract on both sides. On Linux, pass the kernel to the backend using an inherited descriptor and its process-local path. On macOS, prove the framework can consume the held artifact through its boot-loader URL. If it needs a stable named URL, use a private immutable snapshot, validate the snapshot and own it for the server lifetime.

## Risks and verification

For ARM64, require payload beyond the complete 64-byte header. Handle supported legacy size fields and distinguish on-disk payload from declared runtime memory size. Keep the x86 PVH segment checks. The guarantee covers rename and unlink, including a changed symlink target. Operators select a replacement by restarting.
