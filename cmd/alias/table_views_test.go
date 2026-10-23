package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// functionBody returns the body of the top-level function whose declaration
// starts with signature in src, or "" when there is none.
func functionBody(src, signature string) string {
	start := strings.Index(src, signature)
	if start < 0 {
		return ""
	}
	end := strings.Index(src[start:], "\n}\n")
	if end < 0 {
		return src[start:]
	}
	return src[start : start+end]
}

// The model's init only runs its startup checks; the helpers that build a
// table register its table views, so a model compiles and links them only if
// it builds a table. init registered them for every model.
func TestOnlyTheTableHelpersRegisterTheTableViews(t *testing.T) {
	binary := buildGenerator(t)
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.0\n")
	models := filepath.Join(dir, "models")
	writeTestFile(t, filepath.Join(models, "thing.go"), "package models\n\ntype Thing struct {\n\tID   uint\n\tName string\n}\n")
	if out, err := runGenerator(binary, models, "-type=Thing", "-group=resource", "thing.go"); err != nil {
		t.Fatalf("generating: %v\n%s", err, out)
	}
	generated, err := os.ReadFile(filepath.Join(models, "thing_iridium.go"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(generated)

	for _, helper := range []string{"func Table(", "func TableWidget("} {
		body := functionBody(src, helper)
		if body == "" {
			t.Fatalf("no %s...) helper was generated", helper)
		}
		if !strings.Contains(body, "batch.RegisterTableViews[Thing]()") {
			t.Errorf("%s...) doesn't register the table views:\n%s", helper, body)
		}
	}
	init := functionBody(src, "func init() {")
	if !strings.Contains(init, "batch.RegisterUserType[Thing]()") || strings.Contains(init, "RegisterTableViews") {
		t.Errorf("init should run the model's startup checks only:\n%s", init)
	}
}
