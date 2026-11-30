## 1. Make terminal allocation observable

- [x] 1.1 Add request-level tests for ECHO, output processing, an empty mode list, malformed operands and protocol-defined unknown-opcode handling. Inspect termios before guest-side changes.
- [x] 1.2 Decode modes and apply supported settings to the slave before success. Close partial allocations on failure. Exercise shell and exec, resize before startup, and independent settings on sibling channels.

## 2. Match acknowledgements to implemented features

- [x] 2.1 Reject env and agent-forwarding requests. Test reply-requested and no-reply forms, absence of the requested environment variable and agent socket, and successful subsequent exec.
- [x] 2.2 Run packaged SSH protocol tests against the real guest. Compare the first command’s terminal flags and I/O with the original request and rerun terminal lifecycle tests.

## Verification

The baseline acknowledged a truncated ECHO operand. The packaged service now rejects it and accepts a corrected request on the same channel. First-command probes on both Linux KVM and Apple silicon verified ECHO, output processing, and the erase character for exec and shell, while a second terminal retained its defaults. Both reply forms of environment and agent-forwarding requests left the command environment clean. RAM and ext4 passed the terminal suite, including resize, foreground cleanup and final delivery.
