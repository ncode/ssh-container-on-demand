## 1. Reproduce both membership errors

- [x] 1.1 Add two groups that differ only in the last byte of the name. Assert that a 512 MiB member cannot inherit its sibling’s 8 GiB allowance. Include v1 and v2 records, colon-containing paths and an escaped mount field.
- [x] 1.2 Build a mount table with a 4 GiB authoritative group and an unrelated bind exposing a 32 MiB lookalike. Reverse the mount order. Include a delegated-only namespace-relative view, equivalent aliases and two ambiguous relative candidates.

## 2. Resolve the governing hierarchy

- [x] 2.1 Split pathname parsing from scalar normalization. Reuse the existing limit and MiB conversion logic after resolving verified membership.
- [x] 2.2 Implement authoritative mount selection and disambiguation for namespace-relative paths. Cover denied evidence, an active unreadable limit, an absent controller and the hybrid v1/v2 controller choice.

## 3. Verify admission at both entry points

- [x] 3.1 Run the fixture suite and exercise a finite ancestor on a disposable Linux cgroup. Check pre-listen rejection, exact fit, worker rejection after lowering the cap, no hypervisor launch on rejection and successful reuse of the slot after restoring capacity. Record the applied ceiling and limiting source.

The v1/v2 fixtures reproduced the 512 MiB versus 8 GiB sibling error and the 32 MiB versus 4 GiB bind-mount error before the fix. The membership and race checks passed. On Linux KVM a real delegated group with a trailing space rejected automatic and explicit guests above its 448 MiB ancestor. The 769 MiB exact fit started, a reduction to 768 MiB stopped its worker before backend invocation, and restoring capacity allowed a pinned login in the same slot.
