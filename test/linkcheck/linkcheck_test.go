// Package linkcheck builds small programs against Iridium and checks which
// code the linked binary carries for each of their model types. Go compiles
// and links a copy of every generic function per model type it is reached
// for, so code reached for every model costs each one build time and binary
// size: the table stack for a model without a table, or a form lifecycle per
// model where one would do.
package linkcheck

import (
	"bufio"
	"bytes"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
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
}

// tableViewPackages hold the views that render a table, its rows, cells and
// filters, and a table widget.
var tableViewPackages = []string{
	"github.com/iridiumgo/iridium/view/core/table",
	"github.com/iridiumgo/iridium/view/core/widgets",
}

// function is a function linked into a program, and its size in bytes.
type function struct {
	name string
	size int
}

// buildProgram builds main.go, in a module that uses this checkout of
// Iridium, and returns the functions linked into it.
func buildProgram(t *testing.T, main string) []function {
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
	nm := exec.Command("go", "tool", "nm", "-size", binary)
	nm.Dir, nm.Env = dir, env
	out, err := nm.Output()
	if err != nil {
		t.Fatalf("listing the program's symbols: %v", err)
	}
	var functions []function
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 0, 1<<20), 1<<24)
	for scanner.Scan() {
		// "address size type name"; a shape's name has spaces in it.
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 || (fields[2] != "T" && fields[2] != "t") {
			continue
		}
		size, err := strconv.Atoi(fields[1])
		if err != nil {
			t.Fatalf("reading the size of %q: %v", scanner.Text(), err)
		}
		_, name, _ := strings.Cut(scanner.Text(), " "+fields[2]+" ")
		functions = append(functions, function{name: name, size: size})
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

// tableCodeFor returns the names of the linked table functions instantiated
// for a model.
func tableCodeFor(functions []function, typeName, fieldName string) []string {
	var names []string
	for _, f := range modelCodeIn(functions, typeName, fieldName, tablePackages) {
		names = append(names, f.name)
	}
	return names
}

// modelCodeIn returns the linked functions of packages, or of packages
// beneath them, instantiated for a model: those that name its type, or its
// field (a struct type argument is named by its fields, as in
// go.shape.struct { ID uint; Name string }).
func modelCodeIn(functions []function, typeName, fieldName string, packages []string) []function {
	var found []function
	for _, f := range functions {
		if !strings.Contains(f.name, "main."+typeName) && !strings.Contains(f.name, fieldName) {
			continue
		}
		pkg := symbolPackage(f.name)
		for _, p := range packages {
			if pkg == p || strings.HasPrefix(pkg, p+"/") {
				found = append(found, f)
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

// formPackages hold the form lifecycle and the request context it works on.
var formPackages = []string{
	"github.com/iridiumgo/iridium/core/form",
	"github.com/iridiumgo/iridium/core/context/ctxForm",
}

// formLifecycleBudget is how many bytes of code of formPackages a model with
// a form page may link for itself: its typed entry points, the closures that
// call its typed callbacks, and the methods of its typed context and form
// builder that interfaces reach.
const formLifecycleBudget = 48 << 10

const formProgram = `package main

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
)

type contactRecord struct {
	ID             uint
	ContactOnlyKey string
}

type noteRecord struct {
	ID          uint
	NoteOnlyKey string
}

func main() {
	panel.NewPanel(http.NewServeMux()).Path("admin").PanelItems(
		pagepanel.NewPanelFormPage("Contact", "contact", form.NewForm[contactRecord](nil).Schema(
			components.NewInputResolvable[contactRecord, string]("ContactOnlyKey"),
		)),
		pagepanel.NewPanelFormPage("Note", "note", form.NewForm[noteRecord](nil).Schema(
			components.NewInputResolvable[noteRecord, string]("NoteOnlyKey"),
		)),
	).RegisterRoutes()
}
`

// The form lifecycle (the request's draft, the field tree, validation, the
// state contract) is the same for every model, so it is compiled and linked
// once. It was generic, so every model with a form linked a copy of it.
func TestFormLifecycleLinksOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	functions := buildProgram(t, formProgram)
	contact := modelCodeIn(functions, "contactRecord", "ContactOnlyKey", formPackages)
	if len(contact) == 0 {
		t.Fatal("the form's model carries no form code, so the check below would pass whatever is linked")
	}
	size := 0
	for _, f := range contact {
		size += f.size
	}
	if size > formLifecycleBudget {
		slices.SortFunc(contact, func(a, b function) int { return b.size - a.size })
		var largest []string
		for _, f := range contact[:min(len(contact), 10)] {
			largest = append(largest, fmt.Sprintf("%6d %s", f.size, f.name))
		}
		t.Errorf("a model with a form page carries %d bytes of code in %d functions of the form packages, more than %d; the largest:\n%s",
			size, len(contact), formLifecycleBudget, strings.Join(largest, "\n"))
	}
	t.Logf("a model with a form page carries %d bytes of code in %d functions of the form packages", size, len(contact))
}

// fieldMethodBudget is how many methods a field type may link for each model
// that uses it: FieldNode, Resolve and Copy, the optional interfaces it
// implements (a value check, a layout's fields) and the builders the program
// calls. A field type linked every method an interface anywhere declared,
// about twenty per model.
const fieldMethodBudget = 8

// fieldCodeBudget is how many bytes of code of core/field a model with a few
// fields may link for itself. A field's resolver and copy read settings keyed
// by the field's context pointer, compiled once for every model, so what a
// model links is the typed shell of each field type.
const fieldCodeBudget = 28 << 10

const fieldProgram = `package main

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
)

type contactRecord struct {
	ID             uint
	ContactOnlyKey string
	Kind           string
	Active         bool
}

func main() {
	panel.NewPanel(http.NewServeMux()).Path("admin").PanelItems(
		pagepanel.NewPanelFormPage("Contact", "contact", form.NewForm[contactRecord](nil).Schema(
			layout.NewFieldSetResolvable[contactRecord]("Details").Schema(
				components.NewInputResolvable[contactRecord, string]("ContactOnlyKey"),
				components.NewSelectResolvable[contactRecord, string]("Kind"),
				components.NewSwitchResolvable[contactRecord, bool]("Active"),
			),
		)),
	).RegisterRoutes()
}
`

// A field type links few methods for each model that uses it. Interface
// methods are matched by name: once any interface declares GetID() string, a
// type stored in an interface keeps its GetID for every model. Field types
// had twenty such methods, most of them about a field's name and place.
func TestFieldsLinkFewMethodsPerModel(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	functions := buildProgram(t, fieldProgram)
	methods := map[string]map[string]bool{}
	for _, f := range modelCodeIn(functions, "contactRecord", "ContactOnlyKey", []string{"github.com/iridiumgo/iridium/core/field"}) {
		receiver, method, ok := methodOf(f.name)
		if !ok {
			continue
		}
		if methods[receiver] == nil {
			methods[receiver] = map[string]bool{}
		}
		methods[receiver][method] = true
	}
	for _, fieldType := range []string{"components.InputResolvable", "components.SelectResolvable", "components.SwitchResolvable", "layout.FieldSetResolvable"} {
		if len(methods[fieldType]) == 0 {
			t.Fatalf("the model links no methods of %s, so the check below would pass whatever is linked", fieldType)
		}
	}
	for fieldType, names := range methods {
		if len(names) > fieldMethodBudget {
			t.Errorf("%s links %d methods for one model, more than %d: %s",
				fieldType, len(names), fieldMethodBudget, strings.Join(slices.Sorted(maps.Keys(names)), ", "))
		}
	}

	size := 0
	fieldCode := modelCodeIn(functions, "contactRecord", "ContactOnlyKey", []string{"github.com/iridiumgo/iridium/core/field"})
	for _, f := range fieldCode {
		size += f.size
	}
	if size > fieldCodeBudget {
		slices.SortFunc(fieldCode, func(a, b function) int { return b.size - a.size })
		var largest []string
		for _, f := range fieldCode[:min(len(fieldCode), 10)] {
			largest = append(largest, fmt.Sprintf("%6d %s", f.size, f.name))
		}
		t.Errorf("the model links %d bytes of field code, more than %d; the largest:\n%s",
			size, fieldCodeBudget, strings.Join(largest, "\n"))
	}
	t.Logf("the model links %d bytes of field code in %d functions", size, len(fieldCode))
}

// methodOf splits a method's symbol into its receiver type, as package.Type,
// and its name: "core/field/components.(*InputResolvable[...]).Resolve"
// gives "components.InputResolvable" and "Resolve". A closure counts as its
// method.
func methodOf(name string) (receiver, method string, ok bool) {
	open := strings.Index(name, ".(")
	if open < 0 {
		return "", "", false
	}
	pkg := name[strings.LastIndexByte(name[:open], '/')+1 : open]
	rest := strings.TrimPrefix(name[open+2:], "*")
	end := strings.IndexAny(rest, "[)")
	if end < 0 {
		return "", "", false
	}
	close := strings.LastIndex(rest, ").")
	if close < 0 {
		return "", "", false
	}
	method, _, _ = strings.Cut(strings.TrimSuffix(rest[close+2:], "-fm"), ".")
	return pkg + "." + rest[:end], method, true
}

const tableViewsProgram = `package main

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/table/filter"
	widgetTable "github.com/iridiumgo/iridium/core/widget/table"
)

type orderRecord struct {
	ID            uint
	OrderTableKey string
}

type shipmentRecord struct {
	ID               uint
	ShipmentTableKey string
}

func main() {
	var orders []orderRecord
	var shipments []shipmentRecord
	panel.NewPanel(http.NewServeMux()).Path("admin").PanelItems(
		pagepanel.NewPanelTablePage("Orders", "orders", table.NewTable[orderRecord](slicedriver.NewSliceDriver(&orders, nil)).
			Columns(
				components.NewTextColumnResolvable[orderRecord]("OrderTableKey"),
				components.NewBadgeColumnResolvable[orderRecord]("ID"),
			).
			Filters(filter.NewTabFilterResolvable[orderRecord]("OrderTableKey")),
		).HeaderWidgets(widgetTable.NewTableWidgetResolvable("shipments", table.NewTable[shipmentRecord](slicedriver.NewSliceDriver(&shipments, nil)).
			Columns(components.NewTextColumnResolvable[shipmentRecord]("ShipmentTableKey")))),
	).RegisterRoutes()
}
`

// The views of a table, its rows, cells and tab filter, and a table widget,
// are the same for every model, so they are linked once. They were generic,
// and every model with a table linked its own copy: about 250 KB of code.
func TestTableViewsLinkOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	functions := buildProgram(t, tableViewsProgram)
	if found := tableCodeFor(functions, "orderRecord", "OrderTableKey"); len(found) == 0 {
		t.Fatal("the table's model carries no table code, so the check below would pass whatever is linked")
	}
	for _, model := range []struct{ typeName, fieldName string }{
		{"orderRecord", "OrderTableKey"},
		{"shipmentRecord", "ShipmentTableKey"},
	} {
		if found := modelCodeIn(functions, model.typeName, model.fieldName, tableViewPackages); len(found) > 0 {
			names := make([]string, 0, min(len(found), 5))
			for _, f := range found[:min(len(found), 5)] {
				names = append(names, f.name)
			}
			t.Errorf("%s links %d functions of the table views for itself, such as\n  %s",
				model.typeName, len(found), strings.Join(names, "\n  "))
		}
	}
}

// What every panel page has in common (navigation, page tabs, widgets, header
// actions) is keyed by the page's context type, not its model, so it is
// linked once. It was keyed by the model, and every model with a page linked
// its own copy: its navigation and page tab methods, about forty functions.
func TestPanelPageBaseLinksOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	functions := buildProgram(t, formProgram)
	var found []string
	for _, f := range modelCodeIn(functions, "contactRecord", "ContactOnlyKey", []string{"github.com/iridiumgo/iridium/core/page/panel"}) {
		if strings.Contains(f.name, "PanelPageResolvable[") {
			found = append(found, f.name)
		}
	}
	if len(found) > 0 {
		t.Errorf("a model with a form page links %d functions of the shared page base for itself, such as\n  %s",
			len(found), strings.Join(found[:min(len(found), 5)], "\n  "))
	}
}

// A slice driver's filtering, searching and sorting are the same for every
// model, so they are linked once. They were methods of the generic driver,
// and every model a slice driver served linked its own copy.
func TestSliceDriverQueriesLinkOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	functions := buildProgram(t, tableViewsProgram)
	var found []string
	for _, f := range modelCodeIn(functions, "orderRecord", "OrderTableKey", []string{"github.com/iridiumgo/iridium/core/driver/slicedriver"}) {
		for _, shared := range []string{"applyFilters", "applySearch", "applySorting", "checkDefaultFilters", "getFieldIndices"} {
			if strings.Contains(f.name, shared) {
				found = append(found, f.name)
			}
		}
	}
	if len(found) > 0 {
		t.Errorf("a model links %d functions of the slice driver's query code for itself, such as\n  %s",
			len(found), strings.Join(found[:min(len(found), 5)], "\n  "))
	}
}
