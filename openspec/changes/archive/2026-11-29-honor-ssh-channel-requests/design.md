## Context

PTY allocation decodes a modes string but only applies dimensions. The dispatcher accepts env and agent requests even though guestShell constructs a fixed environment and there is no forwarding implementation.

## Decisions

Decode the SSH terminal-mode stream using the established SSH opcode widths and terminator semantics. Apply representable Linux termios settings on the slave before sending success, including input, local and output flags and supported control characters. Keep unspecified settings at their existing values. Follow protocol skip/stop behavior for unrecognized opcodes and reject malformed supported encodings.

Reject env and agent-forwarding requests for this service. This corrects a visible acknowledgment change while preserving the fixed environment. Use the SSH library’s normal WantReply handling. Keep shell, exec, resize and close dispatch independent of a failed request.

## Risks and verification

A partially configured PTY must not become channel state on failure. Close both ends and permit a fresh allocation. Test initial attributes before code inside the guest runs stty and verify terminal settings are isolated across channels.
