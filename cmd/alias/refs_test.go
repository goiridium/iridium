package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// refsApp makes an app's module in a temporary directory, which the test then
// runs in, and returns what runs the go command there.
func refsApp(t *testing.T) func(args ...string) ([]byte, error) {
	t.Helper()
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
	// The generator runs the go command too, to find the packages a model
	// imports.
	for name, value := range map[string]string{"GOWORK": "off", "GOFLAGS": "-mod=mod", "GOPROXY": "off", "GOSUMDB": "off"} {
		t.Setenv(name, value)
	}
	return func(args ...string) ([]byte, error) {
		return exec.Command("go", args...).CombinedOutput()
	}
}

// generateOrder generates orders/order_iridium.go for models.Order beside
// use, the app's own code, compiles both, and returns what it generated.
func generateOrder(t *testing.T, goCmd func(args ...string) ([]byte, error), use string) string {
	t.Helper()
	file := filepath.Join("orders", "order.go")
	writeTestFile(t, file, "package orders\n\n"+use)
	if err := processFile(file, "Order", "models/order.go", "", "resource", true); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(filepath.Join("orders", "order_iridium.go"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := goCmd("vet", "./orders"); err != nil {
		_, refs, _ := strings.Cut(string(generated), "/*# Refs #*/")
		t.Fatalf("the generated code doesn't compile: %v\n%s\n%s", err, out, refs)
	}
	return string(generated)
}

// A key is a union of types, which can't list one twice, and an alias is the
// type it stands for. One declared in another file of the model's package, or
// in a package the model imports, was listed by its own name beside the type:
// "overlapping terms". One that stands for a type the app can't import keeps
// its name.
func TestRefsListATypeOnceHoweverItIsNamed(t *testing.T) {
	goCmd := refsApp(t)
	writeTestFile(t, filepath.Join("models", "order.go"), `package models

import (
	"example.com/app/lib"
	"example.com/app/units"
)

type Order struct {
	ID     uint
	Total  float64
	Price  Money
	Weight units.Weight
	Made   *Moment
	Rush   Flag
	Gift   units.Flag
	Secret lib.Secret
}
`)
	writeTestFile(t, filepath.Join("models", "types.go"), `package models

import clock "time"

type Money = float64

type Moment = clock.Time

type Flag bool
`)
	writeTestFile(t, filepath.Join("units", "units.go"), `package units

type Weight = float64

type Flag bool
`)
	writeTestFile(t, filepath.Join("lib", "lib.go"), `package lib

import "example.com/app/lib/internal/secret"

type Secret = secret.Text
`)
	writeTestFile(t, filepath.Join("lib", "internal", "secret", "secret.go"), "package secret\n\ntype Text string\n")
	generateOrder(t, goCmd, `
import (
	"time"

	"example.com/app/lib"
	"example.com/app/models"
	"github.com/goiridium/iridium/core/ref"
)

var (
	_ ref.Ref[models.Order, float64]    = fPrice
	_ ref.Ref[models.Order, *time.Time] = fMade
	_ ref.Ref[models.Order, lib.Secret] = fSecret
)

func form() {
	Form().Schema(FormInput(fPrice), FormInput(fWeight), FormTime(fMade), FormSwitch(fRush), FormSwitch(fGift), FormInput(fSecret))
}
`)
}

// An outer field or method hides an embedded struct's field of its name, and
// two structs embedded side by side hide each other's: o.Name isn't theirs.
// The generator took both for fName and stopped, or wrote an address the
// compiler refuses.
func TestRefsLeaveOutFieldsAnOuterOneHides(t *testing.T) {
	goCmd := refsApp(t)
	writeTestFile(t, filepath.Join("models", "order.go"), `package models

import "gorm.io/gorm"

type Base struct {
	Name  string
	Note  string
	Label string
	City  string
	Stamps
}

type Stamps struct {
	ID   uint
	By   string
	Note string
}

type Place struct {
	City   string
	Street string
}

type secret struct{ Code string }

type Line struct {
	Base
	Label int
}

type Order struct {
	gorm.Model
	Base
	Place
	*secret
	Name  string
	Lines []Line
}
`)
	writeTestFile(t, filepath.Join("models", "label.go"), "package models\n\nfunc (o *Order) Label() string { return o.Name }\n")
	generated := generateOrder(t, goCmd, `
import (
	"example.com/app/models"
	"github.com/goiridium/iridium/core/ref"
)

var (
	_ ref.Ref[models.Order, string] = fName
	_ ref.Ref[models.Order, string] = fNote
	_ ref.Ref[models.Order, string] = fStreet
	_ ref.Ref[models.Order, string] = fBy
	_ ref.Ref[models.Line, int]     = fLinesLabel
	_ ref.Ref[models.Line, uint]    = fLinesID
)
`)
	for _, hidden := range []string{"fLabel ", "fCity ", "fID ", "fCode "} {
		if strings.Contains(generated, "var "+hidden) {
			t.Errorf("there is a ref %s, to a field that is hidden", hidden)
		}
	}
	writeTestFile(t, filepath.Join("orders", "order_test.go"), "package orders\n\nimport \"testing\"\n\nfunc TestStarts(t *testing.T) {}\n")
	if out, err := goCmd("test", "./orders"); err != nil {
		t.Errorf("the app doesn't start: %v\n%s", err, out)
	}
}

// -refs names a model's fields with typed refs: nested structs, a pointer to
// a struct, a repeater's rows on their own type, and an embedded struct's
// promoted fields. The app's code below uses them with the aliases, and its
// test checks their paths and, by assigning them, their types.
func TestRefsNameTheModelsFields(t *testing.T) {
	goCmd := refsApp(t)
	writeTestFile(t, filepath.Join("models", "order.go"), `package models

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

type Status string

type Paid bool

type Money = float64

type Base struct {
	ID        uint
	CreatedAt time.Time
}

type Address struct{ City string }

type Customer struct {
	Name    string
	Address Address
}

type Line struct {
	Name  string
	Qty   int
	Price Money
	Gift  bool
}

type Order struct {
	Base
	Reference string
	Total     float64
	Status    Status
	Paid      Paid
	Rush      *bool
	Deleted   gorm.DeletedAt
	Points    sql.Null[int]
	Customer  *Customer
	Lines     []Line
	note      string
}
`)
	orders := filepath.Join("orders", "order.go")
	writeTestFile(t, orders, `package orders

import "github.com/goiridium/iridium/core/driver"

func form() *OrderForm {
	return Form().Schema(
		FormInput(fReference),
		FormInput("Total"),
		FormInput(fPoints),
		FormSwitch(fPaid),
		FormSwitch(fRush),
		FormSwitch("Confirm"),
		DisplayText(fDeleted),
		FormRepeater(fLines).Schema(FormInput(fLinesName), FormInput(fLinesQty), FormSwitch(fLinesGift)),
	)
}

func table() *OrderTable {
	return Table().Columns(TextColumn(fCustomerName), TextColumn(fCustomerAddressCity)).DefaultSort(fCreatedAt, driver.Descending)
}
`)
	writeTestFile(t, filepath.Join("orders", "order_test.go"), `package orders

import (
	"testing"
	"time"

	"example.com/app/models"
	"github.com/goiridium/iridium/core/ref"
)

func TestRefs(t *testing.T) {
	var (
		_ ref.Ref[models.Order, float64]       = fTotal
		_ ref.Ref[models.Order, models.Status] = fStatus
		_ ref.Ref[models.Order, time.Time]     = fCreatedAt
		_ ref.Ref[models.Order, *models.Customer] = fCustomer
		_ ref.Ref[models.Line, int]            = fLinesQty
	)
	for got, want := range map[string]string{
		fID.String():                   "ID",
		fCreatedAt.String():            "CreatedAt",
		fCustomerName.String():         "Customer.Name",
		fCustomerAddressCity.String():  "Customer.Address.City",
		fLines.String():                "Lines",
		fLinesName.String():            "Name",
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	form()
	table()
}
`)
	if err := processFile(orders, "Order", "models/order.go", "", "resource", true); err != nil {
		t.Fatal(err)
	}
	// The refs and the keys are for the package they are generated in.
	if private, err := os.ReadFile(filepath.Join("orders", "order_iridium.go")); err != nil {
		t.Fatal(err)
	} else if exported := regexp.MustCompile(`(?m)^(var [A-Z]\w*|type \w*Key\b) `).FindAllString(string(private), -1); !slices.Equal(exported, []string{"type orderKey ", "type orderBoolKey "}) {
		t.Errorf("generated %q, want no exported ref or key", exported)
	}
	if out, err := goCmd("test", "./..."); err != nil {
		generated, _ := os.ReadFile(filepath.Join("orders", "order_iridium.go"))
		t.Fatalf("the generated refs don't work: %v\n%s\n%s", err, out, generated)
	}

	// The aliases' keys refuse, when the app is compiled, a ref on another
	// model and a switch's ref to a field that isn't a bool.
	writeTestFile(t, filepath.Join("customers", "customer.go"), `package customers

import "github.com/goiridium/iridium/core/ref"

type Company struct{ Name string }

var FCompanyName = ref.Of(func(c *Company) *string { return &c.Name })
`)
	for call, want := range map[string]string{
		"FormInput(customers.FCompanyName)":  "ref.Ref[customers.Company, string] does not satisfy orderKey",
		"TextColumn(customers.FCompanyName)": "ref.Ref[customers.Company, string] does not satisfy orderKey",
		"FormSwitch(fTotal)":                 "ref.Ref[models.Order, float64] does not satisfy orderBoolKey",
		"FormSwitch(fLinesQty)":              "ref.Ref[models.Line, int] does not satisfy orderBoolKey",
		"FormInput(ref.As[string](extra))":   "",
	} {
		writeTestFile(t, filepath.Join("orders", "check.go"), "package orders\n\nimport (\n\t\"example.com/app/customers\"\n\t\"example.com/app/models\"\n"+
			"\t\"github.com/goiridium/iridium/core/ref\"\n)\n\nvar _ = customers.FCompanyName\n\n"+
			"var extra = ref.Of(func(o *models.Order) *models.Customer { return o.Customer })\n\nfunc check() { _ = "+call+" }\n")
		out, err := goCmd("vet", "./orders")
		if want == "" {
			if err != nil {
				t.Errorf("%s doesn't compile: %s", call, out)
			}
		} else if err == nil || !strings.Contains(string(out), want) {
			t.Errorf("%s: want a compile error saying %q, got %v:\n%s", call, want, err, out)
		}
	}
	if err := os.Remove(filepath.Join("orders", "check.go")); err != nil {
		t.Fatal(err)
	}
}

// One field of a type the generated file can't write, a func or an unexported
// one, made every alias take a ref on any model: nothing said the check was
// off. Such a field's ref is read as text, and the rest stay checked.
func TestRefsCheckAModelWithATypeTheyCantName(t *testing.T) {
	goCmd := refsApp(t)
	writeTestFile(t, filepath.Join("models", "order.go"), `package models

import "net/netip"

type kind string

type flag bool

type line struct{ Name string }

type Order struct {
	ID    uint
	Hook  func()
	Kind  kind
	Kinds []kind
	Hosts map[netip.Addr]kind
	Rush  flag
	Lines []line
}
`)
	use := `
import (
	"example.com/app/models"
	"github.com/goiridium/iridium/core/ref"
)

type company struct{ Name string }

var companyName = ref.Of(func(c *company) *string { return &c.Name })

var (
	_ ref.Ref[models.Order, string]   = fKind
	_ ref.Ref[models.Order, []string] = fKinds
)

func form() {
	Form().Schema(FormInput(fHook), FormInput(fKind), FormSelect(fKinds), FormSwitch(fRush), FormRepeater(fLines))
}
`
	generateOrder(t, goCmd, use)
	writeTestFile(t, filepath.Join("orders", "check.go"), "package orders\n\nfunc check() { FormInput(companyName) }\n")
	if out, err := goCmd("vet", "./orders"); err == nil || !strings.Contains(string(out), "does not satisfy orderKey") {
		t.Errorf("another model's ref compiled: %v\n%s", err, out)
	}
}

// Rows held in a slice type of the model's own, or named by an alias, got no
// refs for their fields.
func TestRefsNameTheRowsOfANamedSlice(t *testing.T) {
	goCmd := refsApp(t)
	writeTestFile(t, filepath.Join("models", "order.go"), `package models

type Line struct {
	Name string
	Qty  int
}

type Fee struct{ Amount float64 }

type Order struct {
	ID    uint
	Lines Lines
	Fees  []*Charge
}
`)
	writeTestFile(t, filepath.Join("models", "types.go"), "package models\n\ntype Lines []*Line\n\ntype Charge = Fee\n")
	generateOrder(t, goCmd, `
import (
	"example.com/app/models"
	"github.com/goiridium/iridium/core/ref"
)

var (
	_ ref.Ref[models.Order, models.Lines] = fLines
	_ ref.Ref[models.Line, int]           = fLinesQty
	_ ref.Ref[models.Fee, float64]        = fFeesAmount
	_ ref.Ref[models.Order, int]          = ref.Index(fLines, 1, fLinesQty)
)

func form() {
	Form().Schema(FormRepeater(fLines).Schema(FormInput(fLinesName), FormInput(fLinesQty)), FormRepeater(fFees).Schema(FormInput(fFeesAmount)))
}
`)
}

func TestUnexportedNames(t *testing.T) {
	for name, want := range map[string]string{
		"Order": "order", "OrderLine": "orderLine", "SKU": "sku", "APIKey": "apiKey", "A": "a", "order": "order", "V2": "v2",
	} {
		if got := unexported(name); got != want {
			t.Errorf("unexported(%s) = %s, want %s", name, got, want)
		}
	}
}

// A field's type from another package is spelled with the name its import
// most likely declares, which the generated file then imports it by.
func TestGuessPackageName(t *testing.T) {
	for path, want := range map[string]string{
		"time":                        "time",
		"database/sql":                "sql",
		"gorm.io/gorm":                "gorm",
		"gopkg.in/yaml.v3":            "yaml",
		"github.com/jackc/pgx/v5":     "pgx",
		"github.com/mattn/go-sqlite3": "sqlite3",
		"github.com/acme/money-go":    "money",
	} {
		if got := guessPackageName(path); got != want {
			t.Errorf("guessPackageName(%q) = %q, want %q", path, got, want)
		}
	}
}
