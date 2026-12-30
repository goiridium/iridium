package form_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type nestedCompany struct {
	ID   uint
	Name string
}

type nestedCustomer struct {
	ID        uint
	Name      string
	CompanyID uint
	Company   nestedCompany
}

type nestedOrder struct {
	ID         uint
	Number     int
	CustomerID uint
	Customer   nestedCustomer
}

func (m nestedOrder) GetID() string { return strconv.FormatUint(uint64(m.ID), 10) }

// A field two relationships deep ("Customer.Company.Name") showed empty on the
// GORM driver: the form named only the first relationship for it to load.
func TestFieldTwoRelationshipsDeepIsLoaded(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&nestedCompany{}, &nestedCustomer{}, &nestedOrder{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&nestedOrder{Number: 1, Customer: nestedCustomer{Name: "Ada", Company: nestedCompany{Name: "Analytical"}}}).Error; err != nil {
		t.Fatal(err)
	}
	configureStatefulForms(t)
	batch.RegisterUserType[nestedOrder]()
	viewdefaults.RegisterDefaultViews()
	definition := form.New[nestedOrder](gormdriver.New[nestedOrder](db)).ID("order").Operation("edit").Schema(
		[]field.IFormFieldResolvable[nestedOrder]{
			fields.NewInput[nestedOrder]("Customer.Name"),
			fields.NewInput[nestedOrder]("Customer.Company.Name"),
		}...,
	)
	resolvable := form.NewFormResolvable("order/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	initial := httptest.NewRequest(http.MethodGet, "/order/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, _ := renderStatefulFormRequest(t, resolvable, initial)
	shown := map[string]string{}
	for _, f := range checkpoint.FieldsArr {
		if value := f.GetValue(); len(value) > 0 {
			shown[f.GetFormName()] = value[0]
		}
	}
	if shown["Customer.Name"] != "Ada" || shown["Customer.Company.Name"] != "Analytical" {
		t.Fatalf("the form shows %v, want the customer and their company", shown)
	}
}
