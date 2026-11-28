## 1. Discover the effective Linux memory ceiling

- [x] 1.1 Add table-driven fixtures for v2, v1 and hybrid membership and mount metadata. Include a tighter ancestor, a tighter child, a non-root mount root, a namespace-relative membership, an escaped mount point, an absent controller and unlimited ancestors.
- [x] 1.2 Implement byte-wise minimum selection and checked conversion to whole MiB. Cover zero, sub-MiB, exact fit, just over the limit, v1 unlimited values, unreadable active limits and malformed or overflowing values. Verify soft limits do not affect the result.

## 2. Use and verify the ceiling at admission

- [x] 2.1 Route startup planning and worker-side revalidation through the same Linux limit discovery. Preserve image minimums and report requested/required MiB, effective maximum and limit source. Exercise automatic and explicit RAM for ext4 and RAM roots.
- [x] 2.2 Run the service in a disposable delegated cgroup with a finite ancestor on Linux. Demonstrate pre-listen rejection with no VM started and successful admission for a fitting fixture. Test a lower worker limit before a native launch and confirm slot release.
- [x] 2.3 Run platform resource tests and document cgroup visibility, failure diagnostics and the distinction between a per-VM ceiling and runtime headroom.

Verified v1 and v2 fixtures, Linux KVM admission in a disposable cgroup, and the Apple silicon race suite. Both root modes rejected automatic and explicit allocations above a 448 MiB ancestor. A 769 MiB exact fit started, a drop to 768 MiB rejected its worker before hypervisor invocation, and restoring capacity allowed a pinned login in the same slot.

A kernel-filesystem fixture also verified physical-RAM admission when cgroup support is compiled out and failure when a cgroup-capable kernel lacks readable process membership.
