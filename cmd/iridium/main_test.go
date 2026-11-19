package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The CLI shipped cobra's placeholder command: `iridium short` printed
// "short called", and the help listed it as "A brief description of your
// command".
func TestCLIHasNoPlaceholderCommands(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "iridium")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("building the CLI: %v\n%s", err, out)
	}

	help, err := exec.Command(binary, "--help").CombinedOutput()
	if err != nil {
		t.Fatalf("iridium --help: %v\n%s", err, help)
	}
	for _, placeholder := range []string{"short", "A brief description", "useable"} {
		if strings.Contains(string(help), placeholder) {
			t.Errorf("iridium --help contains %q:\n%s", placeholder, help)
		}
	}
	for _, command := range []string{"init", "make:resource", "make:agents"} {
		if !strings.Contains(string(help), command) {
			t.Errorf("iridium --help does not list %s:\n%s", command, help)
		}
	}

	if out, err := exec.Command(binary, "short").CombinedOutput(); err == nil {
		t.Errorf("iridium short succeeded: %s", out)
	}
}
