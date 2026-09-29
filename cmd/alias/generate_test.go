package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// buildGenerator builds this command into a temporary directory.
func buildGenerator(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "generator")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("building the generator: %v\n%s", err, out)
	}
	return binary
}

// runGenerator runs the built command in dir, as go generate does for the
// file it names, and returns its output and error.
func runGenerator(binary, dir string, args ...string) (string, error) {
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	env := make([]string, 0, len(os.Environ()))
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GOFILE=") {
			env = append(env, kv)
		}
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// -templates chooses the templates to generate. It used to be ignored unless
// -group was also passed, explicitly empty, because -group defaulted to
// "resource" and took precedence; the usage text named groups and templates
// that don't exist.
func TestTemplatesFlagSelectsTheTemplates(t *testing.T) {
	binary := buildGenerator(t)
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.0\n")
	models := filepath.Join(dir, "models")
	writeTestFile(t, filepath.Join(models, "thing.go"), "package models\n\ntype Thing struct {\n\tID   uint\n\tName string\n}\n")

	if out, err := runGenerator(binary, models, "-type=Thing", "-templates=form", "thing.go"); err != nil {
		t.Fatalf("-templates=form: %v\n%s", err, out)
	}
	generated, err := os.ReadFile(filepath.Join(models, "thing_iridium.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "func Form(") {
		t.Error("-templates=form generated no form aliases")
	}
	if strings.Contains(string(generated), "func Table(") {
		t.Error("-templates=form also generated the table aliases (the whole resource group)")
	}

	out, err := runGenerator(binary, models, "-type=Thing", "-group=all", "thing.go")
	if err == nil {
		t.Fatal("-group=all, which doesn't exist, succeeded")
	}
	if !strings.Contains(out, "resource") || strings.Contains(out, "admin") || strings.Contains(out, "crud") {
		t.Errorf("unknown group error should list the groups there are (resource), got:\n%s", out)
	}
}
