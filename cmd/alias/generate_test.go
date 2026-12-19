package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goiridium/iridium/cmd/alias/templates"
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

// Each template generated on its own, as -templates allows, must compile: a
// template that leaned on another's imports (widget used table's), imported
// packages it doesn't use (action, page) or skipped the model registration
// the others expect produced a file that did not build.
func TestEachTemplateCompilesOnItsOwn(t *testing.T) {
	if testing.Short() {
		t.Skip("builds generated code")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	sums, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n\n"+
		"require github.com/goiridium/iridium v0.0.0\n\nreplace github.com/goiridium/iridium => "+root+"\n")
	writeTestFile(t, filepath.Join(dir, "go.sum"), string(sums))
	t.Chdir(dir)

	generate := func(pkg, selection, group string) {
		t.Helper()
		model := filepath.Join(pkg, "model.go")
		writeTestFile(t, model, "package "+pkg+"\n\ntype Thing struct {\n\tID   uint\n\tName string\n}\n")
		if err := processFile(model, "Thing", "", selection, group, false); err != nil {
			t.Fatalf("generating %s: %v", pkg, err)
		}
	}
	for _, name := range sortedKeys(templates.AllTemplates) {
		generate("only"+name, name, "")
	}
	generate("resourcegroup", "", "resource")

	cmd := exec.Command("go", "vet", "./...")
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOPROXY=off", "GOSUMDB=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the generated aliases don't build: %v\n%s", err, out)
	}
}

// -templates chooses the templates to generate. It used to be ignored unless
// -group was also passed, explicitly empty, because -group defaulted to
// "resource" and took precedence; the usage text named groups and templates
// that don't exist.
func TestTemplatesFlagSelectsTheTemplates(t *testing.T) {
	binary := buildGenerator(t)
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n")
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

// The form aliases had FormTabs and FormTab but not the wizard: FormWizard
// and WizardStep were commented out as coming after V1, so apps and the docs
// wrote their own helpers. They are generated with the other layouts.
func TestTheFormAliasesIncludeTheWizard(t *testing.T) {
	dir := t.TempDir()
	model := filepath.Join(dir, "model.go")
	writeTestFile(t, model, "package things\n\ntype Thing struct {\n\tID   uint\n\tName string\n}\n")
	if err := processFile(model, "Thing", "", "form", "", false); err != nil {
		t.Fatalf("generating the form aliases: %v", err)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "model_iridium.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\nfunc FormWizard(name string) *wizard.WizardResolvable[Thing] {",
		"\nfunc WizardStep(name string) *wizard.WizardStepResolvable[Thing] {",
		`"github.com/goiridium/iridium/core/field/layout/wizard"`,
	} {
		if !strings.Contains(string(generated), want) {
			t.Errorf("the form aliases lack %q", want)
		}
	}
}

// ListPage passed "List" as the page's slug, so a resource built with it
// served its list at /admin/thing/list and answered 404 at /admin/thing.
func TestListPageIsServedAtItsResourcesPath(t *testing.T) {
	dir := t.TempDir()
	model := filepath.Join(dir, "model.go")
	writeTestFile(t, model, "package things\n\ntype Thing struct {\n\tID   uint\n\tName string\n}\n")
	if err := processFile(model, "Thing", "", "page", "", false); err != nil {
		t.Fatalf("generating the page aliases: %v", err)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "model_iridium.go"))
	if err != nil {
		t.Fatal(err)
	}
	if want := `pages.NewPanelTablePage[Thing]("List", "", t)`; !strings.Contains(string(generated), want) {
		t.Errorf("ListPage does not build %s", want)
	}
}

// The generated file imports Iridium's packages by their own names: fields,
// columns, filters, pages. A model in a package of one of those names, or a
// package that declares one at package level, made a file that did not
// compile ("pages redeclared", "columns already declared through import").
// The model's package and the clashing Iridium import take other names.
func TestGeneratedImportsAvoidTheAppsNames(t *testing.T) {
	if testing.Short() {
		t.Skip("builds generated code")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	sums, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n\n"+
		"require github.com/goiridium/iridium v0.0.0\n\nreplace github.com/goiridium/iridium => "+root+"\n")
	writeTestFile(t, filepath.Join(dir, "go.sum"), string(sums))
	t.Chdir(dir)

	// a model in a package named pages, generated for in another package
	writeTestFile(t, filepath.Join("pages", "book.go"), "package pages\n\ntype Book struct {\n\tID    uint\n\tTitle string\n}\n")
	shelf := filepath.Join("shelf", "book.go")
	writeTestFile(t, shelf, "package shelf\n")
	if err := processFile(shelf, "Book", "pages/book.go", "", "resource", false); err != nil {
		t.Fatal(err)
	}
	// a package that declares columns at package level
	writeTestFile(t, filepath.Join("listing", "vars.go"), "package listing\n\nvar columns = 3\n\nfunc Columns() int { return columns }\n")
	listing := filepath.Join("listing", "thing.go")
	writeTestFile(t, listing, "package listing\n\ntype Thing struct {\n\tID   uint\n\tName string\n}\n")
	if err := processFile(listing, "Thing", "", "", "resource", false); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "vet", "./...")
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOPROXY=off", "GOSUMDB=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the generated aliases don't build: %v\n%s", err, out)
	}
	generated, err := os.ReadFile(filepath.Join("shelf", "book_iridium.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), `pagesmodel "example.com/app/pages"`) {
		t.Errorf("the model's package pages was not renamed beside Iridium's pages:\n%s", generated)
	}
	generated, err = os.ReadFile(filepath.Join("listing", "thing_iridium.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), `ircolumns "github.com/goiridium/iridium/core/table/column/columns"`) {
		t.Errorf("Iridium's columns was not renamed beside the package's own columns:\n%s", generated)
	}
}
