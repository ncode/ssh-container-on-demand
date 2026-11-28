//go:build linux || (darwin && cgo)

package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeConfigDiagnostics(t *testing.T) {
	dir := t.TempDir()
	invalid := filepath.Join(dir, "invalid.yaml")
	if err := os.WriteFile(invalid, []byte("microvm: [\n"), 0600); err != nil {
		t.Fatal(err)
	}
	unreadable := filepath.Join(dir, "unreadable.yaml")
	if err := os.WriteFile(unreadable, []byte("microvm: {}"), 0); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, filename, cause string
	}{
		{"missing", filepath.Join(dir, "missing.yaml"), "no such file"},
		{"malformed", invalid, "yaml: line"},
		{"unreadable", unreadable, "permission denied"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "unreadable" && os.Geteuid() == 0 {
				t.Skip("root can read mode-000 files")
			}
			command := exec.Command(os.Args[0], "-test.run=^TestServeCLIHelper$", "--", "--config", tc.filename, "serve")
			command.Env = append(os.Environ(), "SSHVM_TEST_CLI=1")
			output, err := command.CombinedOutput()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || strings.Count(string(output), tc.filename) != 1 ||
				!strings.Contains(string(output), tc.cause) {
				t.Fatalf("command output = %q, process = %v", output, err)
			}
		})
	}
	t.Run("worker skips config", func(t *testing.T) {
		command := exec.Command(os.Args[0], "-test.run=^TestServeCLIHelper$", "--",
			"--config", invalid, "_microvm-worker", "state", "kernel", "initrd", "rootfs", "invalid", "512", "0", "guest", "0")
		command.Env = append(os.Environ(), "SSHVM_TEST_CLI=1")
		output, err := command.CombinedOutput()
		if err == nil || !strings.Contains(string(output), "worker CPU count") || strings.Contains(string(output), "yaml:") {
			t.Fatalf("command output = %q, process = %v", output, err)
		}
	})
}

func TestServeCLIHelper(t *testing.T) {
	if os.Getenv("SSHVM_TEST_CLI") == "" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			rootCmd.SetArgs(os.Args[i+1:])
			Execute()
			return
		}
	}
	t.Fatal("missing CLI arguments")
}
