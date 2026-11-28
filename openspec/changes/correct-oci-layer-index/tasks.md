## 1. Apply the complete tree

- [ ] 1.1 Add two-layer tests for accepted and rejected file-to-link replacements, surviving aliases, last-child and opaque whiteouts, parent replacement, and explicit metadata arriving after descendants.
- [ ] 1.2 Replace silent omission with deterministic rejection under the existing link policy. Track implicit directories through layer application and write them to the final tree with the correct metadata.

## 2. Bound memory and publish corrected exports

- [ ] 2.1 Measure index costs on supported fixtures. Choose and document production count and byte limits, including fixed entry overhead, variable header metadata and peak scratch allocations.
- [ ] 2.2 Account before retention with overflow-safe arithmetic and release charges on removal. Exercise at-limit and just-over-limit behavior with small test budgets, including whiteouts, deep implicit paths, aliases and transient same-layer entries.
- [ ] 2.3 Advance the export cache generation. Test a pre-existing v2 entry, concurrent preparations, canceled and rejected exports, and continued access by an older reader. Verify the existing streaming and output cap checks still pass.
- [ ] 2.4 Inspect the resulting tree inside a real guest, including the retained empty directory and replacement link. Document cache rebuild and the diagnostic for rejected images.
