## Context

`KernelPath` already opens and parses the ELF before registry access. `hasPVHEntry` can return success from inside the segment loop as soon as one byte at the candidate entry is readable.

## Goals / Non-Goals

Establish file completeness for loadable ranges and a usable physical PVH entry at admission. This check addresses ELF layout and truncation. Instruction semantics and kernel driver configuration still require a boot test.

## Decisions

1. Obtain size from the same opened file used for ELF reads. Validate every `PT_LOAD` declaration before returning success for any note. For file-backed ranges, check offset against file size, then check length against the remaining bytes using subtraction. Verify file size does not exceed memory size and reject unrepresentable offsets before conversion.

2. Allow zero-file-size memory segments. Require the physical entry to refer to actual file-backed bytes in a loadable segment. Retain acceptance of a valid entry in a writable Linux init segment and of stripped kernels. Preserve current note alignment, endianness, machine and physical entry checks.

3. Keep the failure on the existing startup path before OCI resolution. Include `microvm.kernel.path`, PVH context and the invalid extent in the error. Metadata arithmetic makes this check independent of kernel payload size.

## Risks / Trade-offs

Checking only the segment containing the entry misses later truncated segments. Build fixtures with reversed header order, exact EOF, one-byte overrun, memory-only data and offsets near the numeric boundary.
