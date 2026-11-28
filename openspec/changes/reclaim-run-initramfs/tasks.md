## 1. Establish ownership before writing key material

- [ ] 1.1 Exercise interruption during archive preparation and after startup with zero workers. Check the isolated temporary directory for named key-bearing artifacts without logging private material.
- [ ] 1.2 Replace the server-owned named archive with an anonymous seekable handle. Cover failure before and after unlink, write failure, graceful stop and early setup failure.
- [ ] 1.3 Transfer the handle across server, worker and native backend boundaries. Update subprocess fixtures for descriptor ownership, concurrent readers, remapping and partial starts.

## 2. Verify native consumption and recovery

- [ ] 2.1 Boot concurrent guests on Linux KVM and Apple silicon. Verify both read the full archive and authenticate with the pinned disposable key. If macOS needs a pathname, exercise the worker-supervised copy during native startup and teardown.
- [ ] 2.2 Force parent exit during boot and active relay with an independent server sharing the stable cache. Verify cleanup within the teardown bound, the survivor's active session, a fresh login and the same host identity after restart.
- [ ] 2.3 Run graceful and failed-launch cases with both storage modes. Document treatment of legacy orphan files and confirm no broad temporary-directory cleanup can affect an active service.
