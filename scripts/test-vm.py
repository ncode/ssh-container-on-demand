"""Run the packaged VM tests and require each release-critical pass."""
import json
import subprocess
import sys


def main():
    target = "./internal/microvm"
    package = subprocess.check_output(["go", "list", "-f", "{{.ImportPath}}", target],
                                      text=True).strip()
    required = {"TestPackagedKernelPreflight", "TestRealGuestSessions",
                "TestRealGuestSessions/ext4", "TestRealGuestSessions/ram"}
    command = ["go", "test", "-json", "-count=1", "-run",
               "^(TestRealGuestSessions|TestPackagedKernelPreflight)$", target]
    with subprocess.Popen(command, stdout=subprocess.PIPE) as test:
        for line in test.stdout:
            event = json.loads(line)
            sys.stdout.write(event.get("Output", ""))
            if event.get("Package") == package and event["Action"] == "pass":
                required.discard(event.get("Test"))
        if test.wait():
            return 1
    if required:
        print("Missing passing VM tests: " + ", ".join(sorted(required)), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
