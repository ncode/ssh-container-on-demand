BINARY ?= ssh-container-on-demand
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

GUEST_BINARY ?= internal/microvm/assets/guest-bootstrap

.PHONY: build guest-bootstrap test-vm test-packages release-check
ifeq ($(GOOS),darwin)
HOST_ENV = CGO_ENABLED=1 SDKROOT="$$(xcrun --sdk macosx --show-sdk-path)"
else
HOST_ENV = CGO_ENABLED=0
endif

ifneq ($(filter $(GOOS),darwin linux),)
build:
	@set -eu; stage=$$(mktemp -d .guest-build.XXXXXXXX); \
	trap 'rm -rf "$$stage"' 0; trap 'exit 1' HUP INT TERM; \
	$(MAKE) guest-bootstrap GUEST_BINARY="$$stage/guest-bootstrap"; \
	printf '{"Replace":{"internal/microvm/assets/bootstrap":"%s/guest-bootstrap"}}\n' "$$stage" > "$$stage/overlay.json"; \
	$(HOST_ENV) GOOS="$(GOOS)" GOARCH="$(GOARCH)" go build -overlay "$$stage/overlay.json" -o "$(BINARY)" .
ifeq ($(GOOS),darwin)
	codesign --force --sign - --entitlements virtualization.entitlements "$(BINARY)"
endif
else
build:
	go build -o "$(BINARY)" .
endif

guest-bootstrap:
	GOOS=linux GOARCH="$(GOARCH)" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$(GUEST_BINARY)" ./internal/guestbootstrap

test-packages:
	python3 scripts/test-packages.py

test-vm:
	@test "$(GOOS)" = darwin || test "$(GOOS)" = linux || { echo 'test-vm requires a supported macOS or Linux host' >&2; exit 1; }
	@test -n "$(VM_KERNEL)" && test -n "$(VM_IMAGE)" || { echo 'set VM_KERNEL to a compatible guest kernel and VM_IMAGE to an Alpine image matching the host architecture' >&2; exit 1; }
	$(MAKE) build
	@binary="$(BINARY)"; kernel="$(VM_KERNEL)"; \
	case "$$binary" in /*) ;; *) binary="$$PWD/$$binary";; esac; \
	case "$$kernel" in /*) ;; *) kernel="$$PWD/$$kernel";; esac; \
	$(HOST_ENV) SSHVM_TEST_BINARY="$$binary" SSHVM_TEST_KERNEL="$$kernel" SSHVM_TEST_IMAGE="$(VM_IMAGE)" python3 scripts/test-vm.py

release-check:
	@test "$(GOOS)/$(GOARCH)" = "$$(go env GOHOSTOS)/$$(go env GOHOSTARCH)" || { echo 'release-check requires a native build'; exit 1; }
	@printf '%s\n' "$(VM_IMAGE)" | LC_ALL=C grep -Eq '^[^[:space:]@]+@sha256:[0-9a-f]{64}$$' || { echo 'set VM_IMAGE to an image pinned by SHA-256 digest'; exit 1; }
	@set -eu; stage=$$(mktemp -d "$${TMPDIR:-/tmp}/sshvm-release.XXXXXXXX"); \
	trap 'rm -rf "$$stage"' 0; trap 'exit 1' HUP INT TERM; \
	test -f "$(VM_KERNEL)" && cat < "$(VM_KERNEL)" > "$$stage/kernel" && \
	checksum=$$(shasum -a 256 < "$$stage/kernel") && test "$${checksum%% *}" = "$(VM_KERNEL_SHA256)" || \
	{ echo 'set VM_KERNEL and its matching VM_KERNEL_SHA256' >&2; exit 1; }; \
	chmod 0400 "$$stage/kernel"; \
	$(MAKE) test-vm VM_KERNEL="$$stage/kernel"
