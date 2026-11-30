## 1. Validate what the filesystem will receive

- [x] 1.1 Add cold and pre-existing warm archive fixtures covering 255/256-byte components, multibyte names, implicit parents, final aliases and RAM symlink targets of 4095/4096 bytes. Retain ext4 block-size boundary cases.
- [x] 1.2 Implement shared component checks and storage-specific target limits before listening. Include offending name, measured bytes and applicable ceiling in diagnostics.

## 2. Validate effective alias targets

- [x] 2.1 After final layer resolution, check relative targets at every surviving name. Exercise a shallower alias, same-depth aliases, later whiteouts/replacement, an alias preceding its target in a warm tar, and an absolute in-guest symlink.
- [x] 2.2 Apply equivalent checks to already cached archives under the existing resource bounds. Verify invalid inputs fail before a listener, with shared cache entries and unrelated live readers preserved.
- [x] 2.3 On a packaged guest confirm boundary-valid entries can be extracted and read back in each applicable storage mode. Compare safe aliases’ target text and inode identity.

## Verification

Both packaged backends extracted a 255-byte component and preserved the exact 4,095-byte symlink target and inode identity through its alias in RAM and ext4. Fresh and cached startup rejected a 256-byte component, a 4,096-byte target and a shallower relative-symlink alias before listening. Previously cached invalid archives remained byte-for-byte intact, and a guest using another entry in the same cache remained usable. Unit tests also covered multibyte components, implicit parents, forward hard-link chains, whiteouts, replacements and both ext4 block geometries.
