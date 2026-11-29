## Context

A cached tar can end after a complete file and lose all subsequent entries. The general-purpose tar reader accepts this as EOF, so both storage planners can admit a partial image.

## Decisions

Track the physical boundary consumed by the existing tar reader. Distinguish EOF while seeking the next header from a complete two-block terminator, taking entry padding and reader seeking into account. Zero-filled file data cannot stand in for terminators.

## Compatibility and verification

Apply the check to the pinned archive descriptor used by both planners. Valid existing exports including empty archives remain usable. Run storage planner and packaged cache regression checks.
