// Package linkcheck builds small programs against Iridium and checks which
// of their model types the linked binary carries table code for. Go compiles
// and links a copy of every generic function per model type it is reached
// for, so code reached for every model makes each one cost the whole table
// stack, in build time and binary size.
package linkcheck

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// tablePackages hold the generic table, column, filter and table widget code
// and the views that render it.
var tablePackages = []string{
	"github.com/iridiumgo/iridium/core/table",
	"github.com/iridiumgo/iridium/core/widget/table",
	"github.com/iridiumgo/iridium/view/core/table",
	"github.com/iridiumgo/iridium/view/core/widgets",
	"github.com/iridiumgo/iridium/bootstrap/views/typed",
}

// buildProgram builds main.go, in a module that uses this checkout of
// Iridium, and returns the names of the functions linked into it.
func buildProgram(t *testing.T, main string) []string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	sums, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.com/linkcheck\n\ngo 1.27.0\n\n" +
			"require github.com/iridiumgo/iridium v0.0.0\n\nreplace github.com/iridiumgo/iridium => " + root + "\n",
		"go.sum":  string(sums),
		"main.go": main,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	env := append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOPROXY=off", "GOSUMDB=off")
	binary := filepath.Join(dir, "program")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir, build.Env = dir, env
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the program: %v\n%s", err, out)
	}
	nm := exec.Command("go", "tool", "nm", binary)
	nm.Dir, nm.Env = dir, env
	out, err := nm.Output()
	if err != nil {
		t.Fatalf("listing the program's symbols: %v", err)
	}
	var functions []string
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 0, 1<<20), 1<<24)
	for scanner.Scan() {
		// "address type name"; a shape's name has spaces in it.
		fields := strings.SplitN(strings.TrimSpace(scanner.Text()), " ", 3)
		if len(fields) == 3 && (fields[1] == "T" || fields[1] == "t") {
			functions = append(functions, fields[2])
		}
	}
	return functions
}

// symbolPackage returns the import path of the package a function belongs
// to: its name up to the first dot after the last slash, type arguments left
// out.
func symbolPackage(name string) string {
	if i := strings.IndexByte(name, '['); i >= 0 {
		name = name[:i]
	}
	slash := strings.LastIndexByte(name, '/')
	if dot := strings.IndexByte(name[slash+1:], '.'); dot >= 0 {
		return name[:slash+1+dot]
	}
	return name
}

// tableCodeFor returns the linked table functions instantiated for a model:
// those that name its type, or its field (a struct type argument is named by
// its fields, as in go.shape.struct { ID uint; Name string }).
func tableCodeFor(functions []string, typeName, fieldName string) []string {
	var found []string
	for _, name := range functions {
		if !strings.Contains(name, "main."+typeName) && !strings.Contains(name, fieldName) {
			continue
		}
		pkg := symbolPackage(name)
		for _, table := range tablePackages {
			if pkg == table || strings.HasPrefix(pkg, table+"/") {
				found = append(found, name)
				break
			}
		}
	}
	return found
}

const pagesProgram = `package main

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/form"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/table"
)

type settingsRecord struct {
	ID              uint
	SettingsOnlyKey string
}

type orderRecord struct {
	ID            uint
	OrderTableKey string
}

func main() {
	panel.NewPanel(http.NewServeMux()).Path("admin").PanelItems(
		pagepanel.NewPanelFormPage("Settings", "settings", form.NewForm[settingsRecord](nil)),
		pagepanel.NewPanelFormRecordPage("Edit", "settings/{id}/edit", form.NewForm[settingsRecord](nil)),
		pagepanel.NewPanelTablePage("Orders", "orders", table.NewTable[orderRecord](nil)),
	).RegisterRoutes()
}
`

// A model with only form pages carries no table code. Every panel page
// registered the resolvers of every page kind for its model, the table page's
// among them, so a form page linked a table page, and the table it renders,
// for its model.
func TestFormPagesLinkNoTableCode(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	functions := buildProgram(t, pagesProgram)
	if found := tableCodeFor(functions, "orderRecord", "OrderTableKey"); len(found) == 0 {
		t.Fatal("the table page's model carries no table code, so the check below would pass whatever is linked")
	}
	if found := tableCodeFor(functions, "settingsRecord", "SettingsOnlyKey"); len(found) > 0 {
		t.Errorf("a model with only form pages carries %d table functions, such as\n  %s",
			len(found), strings.Join(found[:min(len(found), 5)], "\n  "))
	}
}

const registeredProgram = `package main

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/form"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/table"
)

type noteRecord struct {
	ID                uint
	RegisteredOnlyKey string
}

type orderRecord struct {
	ID            uint
	OrderTableKey string
}

// As each model's generated alias file does.
func init() {
	batch.RegisterUserType[noteRecord]()
	batch.RegisterUserType[orderRecord]()
}

func main() {
	panel.NewPanel(http.NewServeMux()).Path("admin").PanelItems(
		pagepanel.NewPanelFormPage("Notes", "notes", form.NewForm[noteRecord](nil)),
		pagepanel.NewPanelTablePage("Orders", "orders", table.NewTable[orderRecord](nil)),
	).RegisterRoutes()
}
`

// A model registered at startup, as every model's generated alias file does,
// carries no table code unless it builds a table. The registration registered
// the model's column, filter, table and table widget views, so every model
// linked the table stack for itself.
func TestRegisteredModelLinksNoTableViews(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	functions := buildProgram(t, registeredProgram)
	if found := tableCodeFor(functions, "orderRecord", "OrderTableKey"); len(found) == 0 {
		t.Fatal("the table page's model carries no table code, so the check below would pass whatever is linked")
	}
	if found := tableCodeFor(functions, "noteRecord", "RegisteredOnlyKey"); len(found) > 0 {
		t.Errorf("a registered model without a table carries %d table functions, such as\n  %s",
			len(found), strings.Join(found[:min(len(found), 5)], "\n  "))
	}
}
