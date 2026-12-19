package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// -refs names a model's fields with typed refs: nested structs, a pointer to
// a struct, a repeater's rows on their own type, and an embedded struct's
// promoted fields. The app's code below uses them with the aliases, and its
// test checks their paths and, by assigning them, their types.
func TestRefsNameTheModelsFields(t *testing.T) {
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

	writeTestFile(t, filepath.Join("models", "order.go"), `package models

import "time"

type Status string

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
	Name string
	Qty  int
}

type Order struct {
	Base
	Reference string
	Total     float64
	Status    Status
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
		FormInput(FReference),
		FormInput("Total"),
		FormRepeater(FLines).Schema(FormInput(FLinesName), FormInput(FLinesQty)),
	)
}

func table() *OrderTable {
	return Table().Columns(TextColumn(FCustomerName), TextColumn(FCustomerAddressCity)).DefaultSort(FCreatedAt, driver.Descending)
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
		_ ref.Ref[models.Order, float64]       = FTotal
		_ ref.Ref[models.Order, models.Status] = FStatus
		_ ref.Ref[models.Order, time.Time]     = FCreatedAt
		_ ref.Ref[models.Order, *models.Customer] = FCustomer
		_ ref.Ref[models.Line, int]            = FLinesQty
	)
	for got, want := range map[string]string{
		FID.String():                   "ID",
		FCreatedAt.String():            "CreatedAt",
		FCustomerName.String():         "Customer.Name",
		FCustomerAddressCity.String():  "Customer.Address.City",
		FLines.String():                "Lines",
		FLinesName.String():            "Name",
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
	cmd := exec.Command("go", "test", "./...")
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOPROXY=off", "GOSUMDB=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		generated, _ := os.ReadFile(filepath.Join("orders", "order_iridium.go"))
		t.Fatalf("the generated refs don't work: %v\n%s\n%s", err, out, generated)
	}
}
