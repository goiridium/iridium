package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/goiridium/iridium/internal/cmd/genbuilders/templates/rules"
)

func TestGenerateRuleMethodsSupportsComposedInlineFieldColumns(t *testing.T) {
	rendered, err := render(FieldConfig{
		Name:            "SelectColumn",
		TemplateType:    TemplateResolvableTableColumns,
		RuleGroups:      []string{"general"},
		RuleTypeParams:  "T",
		RuleFieldPrefix: "SelectField.",
	}, []byte("package components\n"))
	if err != nil {
		t.Fatal(err)
	}
	generated := string(rendered)

	if !strings.Contains(generated, "SelectColumnResolvable[T]") {
		t.Fatal("expected generated methods to preserve the column's model type parameter")
	}
	if !strings.Contains(generated, "r.SelectField.ValidationRulesArr") {
		t.Fatal("expected generated rules to target the composed form field")
	}
	if !strings.Contains(generated, "r.SelectField.RequiredBool") {
		t.Fatal("expected generated required state to target the composed form field")
	}
}

// A rule template that fails to execute must fail the run. Its error was
// ignored, so the method was left out or cut short, the file was written
// without it and -check compared against that partial output.
func TestRuleTemplateErrorsFailTheRun(t *testing.T) {
	rules.RuleRegistry["broken"] = map[string]string{
		"Broken": "\nfunc (r *{{.Name}}Resolvable[T]) Broken() {{.NoSuchField}}\n",
	}
	t.Cleanup(func() { delete(rules.RuleRegistry, "broken") })

	cfg := FieldConfig{Name: "Input", TemplateType: TemplateResolvableFormFields, RuleGroups: []string{"broken"}}
	if _, err := render(cfg, []byte("package components\n")); err == nil {
		t.Fatal("render succeeded with a rule template that fails to execute")
	}
}

// Loading the generator must not touch the file system: an init function
// created internal/cmd/genbuilders under the working directory, so running
// these tests left internal/cmd/genbuilders/internal/cmd/genbuilders behind.
func TestLoadingTheGeneratorCreatesNoDirectories(t *testing.T) {
	if os.Getenv("GENERATE_BUILDERS_CHILD") == "1" {
		return
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestLoadingTheGeneratorCreatesNoDirectories$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GENERATE_BUILDERS_CHILD=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("running the test binary in %s: %v\n%s", dir, err, out)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		t.Errorf("loading the generator created %s in its working directory", entry.Name())
	}
}

// TestGeneratedBuildersAreUpToDate fails when a generated block differs from
// the generator's output: either a hand edit inside the block (which the next
// `go generate` would erase) or a template change that was never regenerated.
func TestGeneratedBuildersAreUpToDate(t *testing.T) {
	t.Chdir("../../..") // the repository root, where the builders' paths start
	stale, err := staleFiles(builderConfigs())
	if err != nil {
		t.Fatal(err)
	}
	if len(stale) > 0 {
		t.Fatalf("generated builders are out of date; run `go generate ./...` and move any hand-written code out of the generated block:\n  %s", strings.Join(stale, "\n  "))
	}
}
