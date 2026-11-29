## 1. Cover ambiguous and verified mount views

- [x] 1.1 Extend v1 and v2 fixtures with distinct mount IDs. Cover an overmounted leaf, ancestor and individual control file, including a sibling bind on the same device. Show the current wrong capacity or unexpected success.
- [x] 1.2 Exercise stricter and looser covers, both mount-table orders, an independently verified alias, a leaf-only alias missing a required ancestor, and no verified view. Assert the governing ceiling or discovery error for each.

## 2. Verify the data used for admission

- [x] 2.1 Retain mount and membership evidence through the shared resolver. Verify the opened inputs for identity and read from the same objects, including control files used to distinguish a disabled controller from a missing limit.
- [x] 2.2 Handle obscured paths, inconsistent snapshots and denied identity evidence. Use a sufficient alternate view when available. Check error propagation, the bounded retry, verified v1 and v2 ancestors, delegated views, unlimited controllers and the cgroup-free kernel fallback.

## 3. Exercise Linux startup and worker revalidation

- [x] 3.1 In a disposable Linux mount namespace, use real kernel mount identities and the production admission path to verify exact-fit acceptance, rejection one MiB above the governing ceiling, and failure before listener startup when all sufficient views are obscured.
- [x] 3.2 Change the visible mount layout after startup. Verify the worker rejects an indeterminate or insufficient allocation before native launch, reports the appropriate cause and frees the slot. Restore a verified view and confirm a replacement guest can boot. Record which checks exercised real mounts and which used v1 or v2 fixtures.

## Verification

Sixteen v1 and v2 fixture cases failed against the original resolver. The final fixtures passed with both mount orders, alternate views, obscured ancestors and control files, denied reads, verified membership and a bounded snapshot retry. A private Linux cgroup v2 mount namespace verified the packaged service using a real alternate mount: startup accepted 768 MiB and rejected 769 MiB at the verified 768 MiB limit. With the alternate removed, startup and the existing server’s next worker both reported the covered mount. No backend was launched. Restoring the view allowed a replacement guest to boot. Full race, vet and packaged guest suites passed on Linux KVM and Apple silicon macOS.
