## 1. Run the selected package

- [x] 1.1 Use a test-owned registry to serve the fixture by digest. Write a real config with disposable user credentials, a pinned host identity and separate cache and scratch directories.
- [x] 1.2 Launch the exact binary via `serve`, synchronize on its reported listener, and connect the existing SSH assertions to that process. Remove test-side initramfs assembly and direct server construction from this acceptance path.
- [x] 1.3 Register bounded teardown for all partial starts, authentication failures and interrupted assertions. Check exit status and disappearance of test-owned worker state.

## 2. Prove the packaging check

- [x] 2.1 Build a platform-correct negative control missing the embedded bootstrap in isolated build inputs. Assert the same harness rejects it for the expected reason and the ordinary build passes.
- [x] 2.2 Run `make test-vm` on Apple silicon and native Linux KVM in both modes. Exercise failure cleanup and missing inputs. Run `go test -race ./...` separately with live inputs unset and update the test instructions.
