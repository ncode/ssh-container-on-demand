## Context

The layer index resolves hard links to shared entries. A warm flattened tar may list an alias before the data-bearing record. Both storage planners run before listening and ext4 already enforces its geometry-specific link ceiling.

## Decisions

Use byte lengths on the final normalized guest components. Include implicit parents and aliases. For symlinks apply the selected filesystem’s target limit including its terminating NUL where required. Preserve existing ext4 block-size and link-count rules.

After merging layers, validate relative targets at each surviving alias parent. On warm archives reconstruct hard-link relationships independent of tar order and enforce the same policy before admission. Reuse the existing bounded indexing budgets. Keep absolute in-guest symlink behavior and preserve the stored target text.

## Risks and verification

Avoid treating the cache version or source-name check as proof for every alias. Apply validation even to a pre-existing archive accepted by an earlier release. Keep storage-mode-specific limits at admission so a valid shared archive can still serve another supported mode.
