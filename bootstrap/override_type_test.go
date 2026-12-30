package bootstrap_test

import (
	"os/exec"
	"strings"
	"testing"
)

// A view is found by its name and the type of its payload together. An
// override written for another type (InputBlock renders a
// bfield.ITextInputBlock, not a *fields.InputConcrete) was kept where nothing
// looks for it: the page showed Iridium's own view, and nothing was logged.
// A name knows its type now, so such an override doesn't compile, while one
// for the right type, one model's column or a view of the app's own does.
func TestAnOverrideForAnotherTypeDoesNotCompile(t *testing.T) {
	if out, err := exec.Command("go", "build", "./testdata/rightoverride").CombinedOutput(); err != nil {
		t.Errorf("overrides for the right types don't compile: %v\n%s", err, out)
	}
	out, err := exec.Command("go", "build", "./testdata/wrongoverride").CombinedOutput()
	if err == nil {
		t.Fatal("overrides for other types than the views render compile")
	}
	for _, call := range []string{"override.go:14:", "override.go:15:", "override.go:16:"} {
		if !strings.Contains(string(out), call) {
			t.Errorf("no error for the call at %s got:\n%s", call, out)
		}
	}
}
