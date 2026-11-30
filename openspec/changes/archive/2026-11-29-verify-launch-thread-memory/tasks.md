## 1. Implementation and acceptance

- [x] 1.1 Cover distinct leader and launcher limits, including restricted aliases and exact fits. Preserve v2 and no-controller behavior.
- [x] 1.2 Run Linux membership and packaged launch-admission checks; verify the final path uses the launching thread through backend start.

## Verification

A split-thread v1 fixture previously selected the leader limit of 4096. It now selects the launcher limit of 1024 and rejects an alias containing only the leader. The Linux packaged gate passed reduced and exact-fit memory admission after disk preparation in RAM and ext4, including verified mount identities. The final fork remains within the same OS-thread lock.
