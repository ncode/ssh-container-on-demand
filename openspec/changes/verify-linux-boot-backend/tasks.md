## 1. Implementation and acceptance

- [x] 1.1 Check API failures and valid KVM on Linux. Preserve errors for missing devices and executables.
- [x] 1.2 Exercise ELF entries immediately below and at 1 MiB, and note segments in both orders. Keep the native x86 kernel acceptance and existing malformed-load checks.

## Verification

The previous preflight accepted both a below-floor ELF entry and a trailing unrelated note. The revised checks passed both note orders, the exact high-memory floor and the existing malformed-load cases. Linux KVM returned the supported API during packaged boot. The checksum-verified x86-64 service booted RAM and ext4 guests on native KVM, authenticated SSH, exercised PTYs and rejected the ordinary-ELF control.
