package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// executeMakeResource runs make:resource through cobra, as the CLI does, so
// argument checks apply. A panic fails the test instead of the binary.
func executeMakeResource(t *testing.T, args ...string) (err error) {
	t.Helper()
	t.Cleanup(func() {
		if err := CreateResourceCmd.Flags().Set("force", "false"); err != nil {
			t.Error(err)
		}
		if err := CreateResourceCmd.Flags().Set("dir", "./iridium"); err != nil {
			t.Error(err)
		}
	})
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("make:resource %v panicked: %v", args, r)
		}
	}()
	CreateResourceCmd.SetArgs(args)
	CreateResourceCmd.SetOut(io.Discard)
	CreateResourceCmd.SetErr(io.Discard)
	return CreateResourceCmd.Execute()
}

func TestMakeResourceWithoutArgumentsIsAUsageError(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := executeMakeResource(t); err == nil {
		t.Fatal("make:resource without a model name succeeded")
	}
}

// The resource name becomes a directory under ./iridium/resources and a Go
// package name, so it can't climb out of that directory or break the package
// clause; neither can the model name it defaults from.
func TestMakeResourceRefusesNamesThatAreNotPackageNames(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "app")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for _, args := range [][]string{
		{"User", "models/user.go", "../../../escaped"},
		{"User", "models/user.go", "../../escaped"},
		{"User", "models/user.go", "nested/name"},
		{"User", "models/user.go", "Blog-Post"},
		{"User", "models/user.go", ""},
		{"../../../Escaped"},
		{"user"},
	} {
		if err := executeMakeResource(t, args...); err == nil {
			t.Errorf("make:resource %q succeeded", args)
		}
	}
	for _, path := range []string{
		filepath.Join(root, "escaped_resource"),
		filepath.Join(dir, "escaped_resource"),
		filepath.Join(dir, "iridium", "resources", "nested"),
		filepath.Join(dir, "iridium", "resources", "Blog-Post_resource"),
		filepath.Join(dir, "iridium", "resources", "_resource"),
		filepath.Join(dir, "iridium", "resources", "user_resource"),
	} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("make:resource wrote %s", path)
		}
	}
}

// userModel is the model file the make:resource tests generate a resource for.
const userModel = `package models

type User struct {
	ID    uint
	Name  string
	Email string
}
`

// Running make:resource again for the same model must not wipe the files the
// first run wrote, which the developer has usually edited since.
func TestMakeResourceDoesNotOverwriteWithoutForce(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n")
	writeFile(t, filepath.Join(dir, "models", "user.go"), userModel)
	if err := executeMakeResource(t, "User"); err != nil {
		t.Fatal(err)
	}
	edited := filepath.Join(dir, "iridium", "resources", "user_resource", "resource.go")
	original, err := os.ReadFile(edited)
	if err != nil {
		t.Fatal(err)
	}
	handEdit := string(original) + "\n// A field added by hand.\n"
	writeFile(t, edited, handEdit)

	if err := executeMakeResource(t, "User"); err == nil {
		t.Error("a second make:resource for the same model succeeded without --force")
	}
	if got, _ := os.ReadFile(edited); string(got) != handEdit {
		t.Fatal("a second make:resource overwrote the hand-edited resource.go")
	}

	if err := executeMakeResource(t, "User", "--force"); err != nil {
		t.Fatalf("make:resource --force: %v", err)
	}
	if got, _ := os.ReadFile(edited); string(got) != string(original) {
		t.Fatal("make:resource --force did not rewrite resource.go")
	}
}

// A harness for generated resources: it mounts them in a panel, each over the
// slice driver its driver.go writes, and loads each of their pages.
const resourceHarness = `package harness_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"example.com/app/iridium/resources/order_resource"
	"example.com/app/iridium/resources/user_resource"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
)

func TestGeneratedResources(t *testing.T) {
	cfg := config.New()
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = config.EnvTest
	mux := http.NewServeMux()
	admin := panel.New(mux).ID("admin").Path("admin").PanelItems(
		user_resource.New(),
		order_resource.New(),
	).PanelMiddleware(middleware.Spa) // puts the sidebar around each page
	app, err := iridium.NewApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterPanels(admin).Initialize(mux)

	for _, path := range []string{
		"/admin/user", "/admin/user/create", "/admin/user/1/view", "/admin/user/1/edit",
		"/admin/order", "/admin/order/create", "/admin/order/1/view", "/admin/order/1/edit",
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200:\n%s", path, rec.Code, rec.Body.String())
		}
	}

	// The test added a display field for Name to the user's Details: the
	// view page shows the value, with no input or submit button.
	view := httptest.NewRecorder()
	mux.ServeHTTP(view, httptest.NewRequest(http.MethodGet, "/admin/user/1/view", nil))
	body := view.Body.String()
	if !strings.Contains(body, "ir-display") || !strings.Contains(body, "Ada") {
		t.Errorf("the view page does not show the Name display field:\n%s", body)
	}
	if strings.Contains(body, ` + "`" + `name="Name"` + "`" + `) || strings.Contains(body, ` + "`" + `type="submit"` + "`" + `) {
		t.Errorf("the view page renders an input or a submit button:\n%s", body)
	}

	// The scaffold left its pages unlinked: nothing in the UI opened the view
	// or edit page. A row opens its view page, whose Edit button opens the
	// edit page.
	list := httptest.NewRecorder()
	mux.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/admin/user", nil))
	if !strings.Contains(list.Body.String(), ` + "`" + `hx-get="/admin/user/1/view"` + "`" + `) {
		t.Errorf("a row does not open its view page:\n%s", list.Body.String())
	}
	if !regexp.MustCompile(` + "`" + `aria-label="User"[^>]*>\s*<svg` + "`" + `).MatchString(list.Body.String()) {
		t.Errorf("the resource has no icon in the sidebar:\n%s", list.Body.String())
	}
	if !strings.Contains(body, "/admin/user/1/view/header-actions/edit") {
		t.Errorf("the view page has no Edit button:\n%s", body)
	}
	edit := httptest.NewRecorder()
	mux.ServeHTTP(edit, httptest.NewRequest(http.MethodPost, "/admin/user/1/view/header-actions/edit", nil))
	if !strings.Contains(fmt.Sprint(edit.Header()), "/admin/user/1/edit") {
		t.Errorf("Edit does not open the edit page: %d %v\n%s", edit.Code, edit.Header(), edit.Body.String())
	}
}
`

// make:resource must write a resource that compiles against the current API
// and serves its list, view, create and edit pages, whatever the model's
// package is called (here also "form", like an Iridium package it imports).
func TestMakeResourceBuildsAndServesTheResource(t *testing.T) {
	dir := newAppModule(t)
	writeFile(t, filepath.Join(dir, "models", "user.go"), userModel)
	writeFile(t, filepath.Join(dir, "store", "form", "order.go"), "package form\n\ntype Order struct {\n\tID    uint\n\tTotal int\n}\n")
	t.Chdir(dir)
	if err := executeMakeResource(t, "User"); err != nil {
		t.Fatal(err)
	}
	if err := executeMakeResource(t, "Order", filepath.Join("store", "form", "order.go")); err != nil {
		t.Fatal(err)
	}
	// Seed each resource's records and fill the user's Details, as a
	// developer would.
	fill(t, filepath.Join(dir, "iridium", "resources", "user_resource", "driver.go"),
		"var records []models.User", `var records = []models.User{{ID: 1, Name: "Ada", Email: "ada@example.com"}}`)
	fill(t, filepath.Join(dir, "iridium", "resources", "order_resource", "driver.go"),
		"var records []model.Order", "var records = []model.Order{{ID: 1, Total: 12}}")
	fill(t, filepath.Join(dir, "iridium", "resources", "user_resource", "resource.go"),
		"func Details() *UserForm {\n\treturn Form(Driver()).\n\t\tSchema()",
		"func Details() *UserForm {\n\treturn Form(Driver()).\n\t\tSchema(DisplayText(\"Name\"))")

	writeFile(t, filepath.Join(dir, "harness", "harness_test.go"), resourceHarness)
	// The resource writes its alias helpers on go generate; none of its own
	// names may clash with them (Form, Table, OrderResource, ...).
	runGo(t, dir, "generate", "./...")
	for _, resource := range []string{"user_resource", "order_resource"} {
		if _, err := os.Stat(filepath.Join(dir, "iridium", "resources", resource, "resource_iridium.go")); err != nil {
			t.Errorf("go generate wrote no aliases for %s: %v", resource, err)
		}
	}
	runGo(t, dir, "vet", "./...")
	runGo(t, dir, "test", "-count=1", "./...")
}

// fill replaces old with new in a generated file, failing if old isn't there.
func fill(t *testing.T, path, old, new string) {
	t.Helper()
	generated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), old) {
		t.Fatalf("%s has no %q to fill:\n%s", path, old, generated)
	}
	writeFile(t, path, strings.Replace(string(generated), old, new, 1))
}

// The model has to be an importable struct the command can find.
func TestMakeResourceChecksTheModel(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n")
	writeFile(t, filepath.Join(dir, "models", "user.go"), userModel)
	writeFile(t, filepath.Join(dir, "main.go"), "package main\n\ntype Account struct{ ID uint }\n\nfunc main() {}\n")
	for _, args := range [][]string{
		{"Customer"},                      // no models/customer.go
		{"Account", "models/user.go"},     // no such struct in the file
		{"Account", "main.go", "account"}, // package main can't be imported
	} {
		if err := executeMakeResource(t, args...); err == nil {
			t.Errorf("make:resource %q succeeded", args)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "iridium")); err == nil {
		t.Error("make:resource wrote files for a model it could not use")
	}
}

// make:resource wrote to ./iridium/resources even after init put the panel
// somewhere else; --dir names the directory init was given.
func TestMakeResourceWritesUnderTheGivenDir(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n")
	writeFile(t, filepath.Join(dir, "models", "user.go"), userModel)
	if err := executeMakeResource(t, "User", "--dir", "internal/admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "internal", "admin", "resources", "user_resource", "resource.go")); err != nil {
		t.Errorf("make:resource --dir internal/admin wrote no resource there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "iridium")); err == nil {
		t.Error("make:resource --dir internal/admin still wrote under ./iridium")
	}
}
