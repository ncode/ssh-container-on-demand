BINARY ?= ssh-container-on-demand
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

.PHONY: build guest-bootstrap test-vm
ifeq ($(GOOS),darwin)
build: guest-bootstrap
	SDKROOT="$$(xcrun --sdk macosx --show-sdk-path)" && \
	SDKROOT="$$SDKROOT" CGO_ENABLED=1 go build -o "$(BINARY)" .
	codesign --force --sign - --entitlements virtualization.entitlements "$(BINARY)"
else ifeq ($(GOOS),linux)
build: guest-bootstrap
	GOOS=linux GOARCH="$(GOARCH)" CGO_ENABLED=0 go build -o "$(BINARY)" .
else
build:
	go build -o "$(BINARY)" .
endif

guest-bootstrap:
	GOOS=linux GOARCH="$(GOARCH)" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o internal/microvm/assets/guest-bootstrap ./internal/guestbootstrap

test-vm:
	@test "$(GOOS)" = darwin || test "$(GOOS)" = linux || { echo 'test-vm requires a supported macOS or Linux host' >&2; exit 1; }
	@test -n "$(VM_KERNEL)" && test -n "$(VM_IMAGE)" || { echo 'set VM_KERNEL to a compatible guest kernel and VM_IMAGE to an Alpine image matching the host architecture' >&2; exit 1; }
	$(MAKE) build
	SSHVM_TEST_BINARY="$(abspath $(BINARY))" SSHVM_TEST_KERNEL="$(abspath $(VM_KERNEL))" SSHVM_TEST_IMAGE="$(VM_IMAGE)" go test -count=1 -v -run '^TestRealGuestSessions$$' ./internal/microvm
