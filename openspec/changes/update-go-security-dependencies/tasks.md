## 1. Update build inputs

- [x] 1.1 Update x/crypto, klauspost/compress and yaml.v2 to the tested selections. Review the resulting x/net and x/text upgrades and checksum changes.
- [x] 1.2 Set the Go directive and README minimum to 1.26.0. Confirm the release builds using that minimum toolchain.

## 2. Verify the release

- [x] 2.1 Build from clean sources with `make`, verify the virtualization entitlement, and run `go test -race ./...` on the supported host.
- [x] 2.2 Run source-mode `govulncheck .` on the cgo-enabled Darwin ARM64 host and `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 govulncheck ./internal/guestbootstrap`. Confirm the six audited findings are clear.
- [x] 2.3 Use the new signed build to authenticate and run a command in both disk modes, using disposable keys. Record the toolchain and the pass/fail result.

Verified with Go 1.26.0 on Apple silicon. The signed build, race suite and public-key SSH command passed in both storage modes. The source scans found no called vulnerabilities on either target. Open Code Review excluded README.md, go.mod and go.sum by file type. The dependency graph and the Go prerequisite were checked locally.
