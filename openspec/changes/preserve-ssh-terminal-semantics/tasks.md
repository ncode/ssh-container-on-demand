## 1. Make pre-start resize dispatch testable

- [x] 1.1 Add bounded SSH client cases for two resizes after PTY allocation and before shell or exec. Assert the first size reported by the shell, close-before-start cleanup and a working sibling channel.
- [x] 1.2 Adapt the channel request path so pending dimensions cannot block shell, exec or close. Exercise a resize concurrent with startup and another after the shell is running.

## 2. Preserve terminal output

- [x] 2.1 Add a packaged probe that emits LF, CRLF and split writes with output processing disabled, then repeats with known cooked settings. Compare exact returned bytes and direct exit status.
- [x] 2.2 Route PTY output through the raw SSH channel. Rerun direct statuses 0 and 23, final-marker delivery with a retained slave, stdin EOF and non-PTY stdout/stderr tests.

## 3. Collect foreground pipelines safely

- [x] 3.1 Create a synchronized job-control fixture that confirms the group leader was reaped and a foreground member is still live. Close the channel while a sibling remains authenticated.
- [x] 3.2 Implement terminal-session ownership checks and bounded cleanup for surviving members. Confirm the remaining member and direct shell disappear, sibling and unrelated jobs survive, and closure during final drain remains safe.
- [x] 3.3 Run race tests and the packaged terminal cases for RAM and ext4 on Linux KVM and Apple silicon. Record byte comparisons, observed dimensions, status and cleanup times.

Six packaged regressions failed on the earlier guest. With the fix, RAM and ext4 sessions on Apple silicon and Linux KVM started at 36 rows by 90 columns after two pre-start changes, reached 40 by 100 across startup, and matched the raw and cooked byte sequences including split writes. Direct status 23 survived both byte checks. Closing a pre-start session restored its previous devpts listing. The leaderless foreground member and shell disappeared in 1–12 ms while a background job and sibling channel survived. Existing direct statuses 0 and 23 arrived after the one-second final drain. Both native packaged suites and the host race suites passed.
