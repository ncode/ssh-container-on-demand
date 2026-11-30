## 1. Capture direct exit and retained-terminal behavior

- [x] 1.1 Add a packaged SSH fixture that confirms its descendant has the slave open before shell exit. Check a final marker and statuses 0 and 23 on a reading PTY client. Keep the descendant alive beyond a five-second test deadline.
- [x] 1.2 Add synchronized cases for channel closure while the shell is running and just after direct exit. Observe termination of the channel’s relay or owned descriptors and use an independent command on a sibling channel.

## 2. Bound the drain and verify compatibility

- [x] 2.1 Separate process-group cancellation from terminal I/O ownership in runTerminal and waitSession. Start the one-second drain on direct exit. Handle output completing first, timeout, cancellation and failed startup with a single close and reap path.
- [x] 2.2 Verify ordinary interactive input, resize, nested PTY I/O, final output, stdin EOF and non-PTY exit statuses. Run the race suite and packaged ext4 and RAM checks on the native backends. Record observed exit status and completion times.

The previous package returned status after 7.99 seconds. With the fix, statuses 0 and 23 arrived in 1.001–1.006 seconds in both storage modes on Apple silicon and Linux KVM. The native suites also checked post-exit and running-channel closure, terminal descriptor release, interactive resize and sibling commands. Both race suites passed.
