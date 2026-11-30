"""Run the cross-architecture release check from the repository root."""
import hashlib
import json
import os
import shutil
import struct
import subprocess
import tempfile
import time
from contextlib import ExitStack
from pathlib import Path


def verify(package, guest, machine):
    data = package.read_bytes()
    payload = guest.read_bytes()
    for image in (data, payload):
        if image[:6] != b"\x7fELF\x02\x01" or struct.unpack_from("<H", image, 18)[0] != machine:
            raise ValueError("incorrect ELF target for guest package")
    if payload not in data:
        raise ValueError("expected guest payload missing from package")


def check_release_kernel(work):
    src = work / "snapshot fixtures"
    src.mkdir()
    kernel = src / "guest kernel"
    seen = src / "tested kernel"
    scratch = src / "private snapshots"
    scratch.mkdir()
    # Stand in for the build/test consumer and rotate the original path on entry.
    recipe = """
test-vm:
	@mv replacement 'guest kernel'
	@printf '%s' "$(VM_KERNEL)" > 'tested kernel'
	@test "$$(cat < "$(VM_KERNEL)")" = approved
	@test "$$FAIL_SUITE" != yes
"""
    (src / "Makefile").write_text(Path("Makefile").read_text() + recipe)
    digest = hashlib.sha256(b"approved").hexdigest()
    for checksum, fail_suite in [(digest, False), (digest, True), ("0" * 64, False)]:
        kernel.write_bytes(b"approved")
        (src / "replacement").write_bytes(b"replacement")
        seen.unlink(missing_ok=True)
        result = subprocess.run(["make", "release-check", "VM_KERNEL=guest kernel",
                                 "VM_KERNEL_SHA256=" + checksum, "VM_IMAGE=fixture@sha256:" + "0" * 64],
                                cwd=src, env=dict(os.environ, TMPDIR=str(scratch),
                                                  FAIL_SUITE="yes" if fail_suite else "no"),
                                capture_output=True, text=True)
        if (result.returncode == 0) != (checksum == digest and not fail_suite):
            raise AssertionError("incorrect snapshot verification result: " + result.stderr)
        if checksum == digest:
            private = Path(seen.read_text())
            if (src / private).exists() or kernel.read_bytes() != b"replacement":
                raise AssertionError("release did not clean up its independent snapshot")
        elif seen.exists():
            raise AssertionError("mismatched kernel reached test-vm")
        if list(scratch.glob("sshvm-release.*")):
            raise AssertionError("release left temporary fixture data")


def check(work):
    check_release_kernel(work)
    src = work / "src"
    src.mkdir()
    files = subprocess.check_output(["git", "ls-files", "-co", "--exclude-standard", "-z",
                                     "--", "Makefile", "main.go", "go.mod", "go.sum", "cmd",
                                     "internal", "scripts", "virtualization.entitlements"]).split(b"\0")
    for filename in filter(None, files):
        p = Path(os.fsdecode(filename))
        (src / p.parent).mkdir(exist_ok=True, parents=True)
        shutil.copyfile(p, src / p)
    machines = {"amd64": 62, "arm64": 183}
    real_go = shutil.which("go")
    for arch in machines:
        subprocess.run([real_go, "build", "-trimpath", "-ldflags=-s -w", "-o",
                        work / ("guest-" + arch), "./internal/guestbootstrap"], cwd=src,
                       env=dict(os.environ, GOOS="linux", GOARCH=arch, CGO_ENABLED="0"), check=True)
    wrapper = work / "go"
    wrapper.write_text("""#!/bin/sh
for last do :; done
if [ "$1" = test ] && [ -n "$EXPECTED_KERNEL" ]; then
    cd / || exit 1
    test "$SSHVM_TEST_KERNEL" -ef "$EXPECTED_KERNEL" || exit 1
    test "$SSHVM_TEST_BINARY" -ef "$EXPECTED_BINARY" || exit 1
    cat "$EXPECTED_RESULTS"
    exit "${EXPECTED_EXIT:-0}"
fi
if [ -n "$GATE" ] && [ "$1" = build ] && [ "$last" = . ]; then
    touch "$GATE/$GOARCH.ready"
    while [ ! -f "$GATE/$GOARCH.go" ]; do sleep 0.05; done
    [ ! -f "$GATE/$GOARCH.fail" ] || exit 31
fi
exec "$REAL_GO" "$@"
""")
    wrapper.chmod(0o755)
    env = dict(os.environ, REAL_GO=real_go, PATH=str(work) + os.pathsep + os.environ["PATH"])

    def overlap(gate, fail):
        gate.mkdir()
        with ExitStack() as cleanup:
            builds = {}
            for arch in machines:
                proc = subprocess.Popen(["make", "build", "GOOS=linux", "GOARCH=" + arch,
                                         "BINARY=" + str(gate / arch)], cwd=src, env=dict(env, GATE=str(gate)))
                builds[arch] = proc
                cleanup.callback(proc.wait, timeout=120)
                # Release a waiting compiler even if the test aborts early.
                cleanup.callback((gate / (arch + ".go")).touch)
                until = time.monotonic() + 120
                while not (gate / (arch + ".ready")).exists():
                    if proc.poll() is not None or time.monotonic() >= until:
                        raise RuntimeError("host compiler never reached embed step: " + arch)
                    time.sleep(0.05)
            if fail:
                (gate / "amd64.fail").touch()
            for arch in machines:
                (gate / (arch + ".go")).touch()
            for arch, proc in builds.items():
                rc = proc.wait(timeout=120)
                if fail and arch == "amd64":
                    if rc == 0:
                        raise AssertionError("interrupted host compiler unexpectedly succeeded")
                else:
                    if rc != 0:
                        raise AssertionError("host compilation failed")
                    verify(gate / arch, work / ("guest-" + arch), machines[arch])

    overlap(work / "interrupted", True)
    gate = work / "retry"
    overlap(gate, False)
    fixtures = src / "VM fixtures"
    fixtures.mkdir()
    kernel, binary = fixtures / "guest kernel", fixtures / "test service"
    kernel.touch()
    package = subprocess.check_output([real_go, "list", "-f", "{{.ImportPath}}", "./internal/microvm"],
                                      cwd=src, env=dict(env, GOOS="linux", GOARCH="amd64"), text=True).strip()
    required = ["TestPackagedKernelPreflight", "TestRealGuestSessions",
                "TestRealGuestSessions/ext4", "TestRealGuestSessions/ram"]
    passes = [dict(Action="pass", Package=package, Test=name) for name in required]
    results = work / "events.jsonl"

    def events(records):
        results.write_text("".join(json.dumps(record) + "\n" for record in records))

    events(passes)
    for relative in (True, False):
        inputs = [p.relative_to(src) if relative else p for p in (kernel, binary)]
        subprocess.run(["make", "test-vm", "GOOS=linux", "GOARCH=amd64", "VM_IMAGE=fixture",
                        "VM_KERNEL=" + str(inputs[0]), "BINARY=" + str(inputs[1])], cwd=src,
                       env=dict(env, GATE="", EXPECTED_KERNEL=str(kernel), EXPECTED_BINARY=str(binary),
                                EXPECTED_RESULTS=str(results)), check=True)
    for description, records, status in [
        ("no tests", [], 0),
        *[(name, [r for r in passes if r["Test"] != name], 0) for name in required],
        ("skipped RAM", passes[:-1] + [dict(passes[-1], Action="skip")], 0),
        ("wrong package", [dict(r, Package="unrelated") for r in passes], 0),
        ("test process failed", passes, 1),
    ]:
        events(records)
        result = subprocess.run(["make", "test-vm", "GOOS=linux", "GOARCH=amd64",
                                 "BINARY=" + str(binary), "VM_KERNEL=" + str(kernel), "VM_IMAGE=fixture"],
                                cwd=src, env=dict(env, EXPECTED_KERNEL=str(kernel), EXPECTED_BINARY=str(binary),
                                                  EXPECTED_RESULTS=str(results), EXPECTED_EXIT=str(status)),
                                capture_output=True, text=True)
        if result.returncode == 0:
            raise AssertionError("accepted incomplete VM test run: " + description)
    # Use actual amd64 hosts with a missing guest and a substituted arm64 guest.
    env = dict(os.environ, GOOS="linux", GOARCH="amd64", CGO_ENABLED="0")
    overlay = work / "wrong.json"
    overlay.write_text(json.dumps({"Replace": {str(src / "internal/microvm/assets/bootstrap"):
                                               str(work / "guest-arm64")}}))
    for label, options in [("missing", []), ("wrong", ["-overlay", str(overlay)])]:
        package = work / label
        subprocess.run([real_go, "build", *options, "-o", package, "."], cwd=src, env=env, check=True)
        try:
            verify(package, work / "guest-amd64", machines["amd64"])
        except ValueError as err:
            if "guest payload missing" not in str(err):
                raise
            continue
        raise AssertionError("incorrect guest payload passed verification")
    print("Verified overlapping Linux packages, interrupted peer, retry and both negative controls.")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as directory:
        check(Path(directory))
