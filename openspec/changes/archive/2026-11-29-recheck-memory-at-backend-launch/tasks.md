## 1. Test the final admission boundary

- [x] 1.1 Add a synchronized worker test that lowers the ceiling only after private disk preparation. Record native backend invocation count, cleanup and slot reuse.
- [x] 1.2 Cover an exact fit, one MiB above the new limit, loss of verified mount evidence, and restoration of a sufficient limit. Include RAM mode and automatically sized memory.

## 2. Revalidate and exercise Linux launch

- [x] 2.1 Keep the early check and call the verified resolver on the resolved allocation immediately before backend invocation. Return the specific discovery or capacity error.
- [x] 2.2 In a disposable Linux namespace run packaged startup, change the test-owned cgroup at the preparation barrier and verify zero backend launches on rejection. Restore capacity and boot a replacement. Run the existing mount identity suite.

## Verification

The baseline invoked the backend after the limit fell in both RAM and ext4 modes. The packaged test uses a Go build overlay to insert a synchronous test gate immediately before backend command construction. The gate verifies a completed ext4 filesystem when a private disk is present. The service distributed to users contains only the additional capacity check.

In a private Linux mount namespace the 769 MiB ext4 allocation and automatically sized 512 MiB RAM allocation each rejected a limit one MiB below their selected size. Obscuring the governing control also failed closed. Both failures produced the expected diagnostic, removed state and recorded zero backend invocations. Restoring the exact ceiling allowed a pinned SSH login and exactly one launch. The existing governing-mount suite passed.
