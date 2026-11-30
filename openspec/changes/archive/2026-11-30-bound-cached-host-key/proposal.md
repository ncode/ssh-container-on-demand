## Why

The key parser accepts a valid PEM block surrounded by unrelated bytes. The service currently embeds the entire file and reads it without a size limit.

## What Changes

Host-key loading SHALL accept one parseable private key in a file at most 64 KiB long, allow surrounding whitespace, and pass only the validated PEM block to guest preparation.

## Capabilities

### Modified Capabilities

- `guest-boot-preflight` gains the requirement “Only one bounded private key enters the boot archive”.

## Impact

Canonical and pending identity reads on both host backends. Operator error messages reveal no private-key bytes.
