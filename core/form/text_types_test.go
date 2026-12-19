package form_test

import (
	"context"
	sqldriver "database/sql/driver"
	"encoding/hex"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	irdriver "github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// textUUID is shaped like github.com/google/uuid's UUID: an array that writes
// and reads itself as text.
type textUUID [16]byte

func (u textUUID) String() string {
	return hex.EncodeToString(u[:4]) + "-" + hex.EncodeToString(u[4:6]) + "-" + hex.EncodeToString(u[6:8]) + "-" +
		hex.EncodeToString(u[8:10]) + "-" + hex.EncodeToString(u[10:])
}

func (u textUUID) MarshalText() ([]byte, error) { return []byte(u.String()), nil }

func (u *textUUID) UnmarshalText(b []byte) error {
	s := string(b)
	if len(s) != 36 {
		return fmt.Errorf("%q is no uuid", s)
	}
	raw, err := hex.DecodeString(s[0:8] + s[9:13] + s[14:18] + s[19:23] + s[24:])
	if err != nil {
		return err
	}
	copy(u[:], raw)
	return nil
}

func (u textUUID) Value() (sqldriver.Value, error) { return u.String(), nil }

func (u *textUUID) Scan(src any) error {
	s, ok := src.(string)
	if !ok {
		return fmt.Errorf("can't scan %T as a uuid", src)
	}
	return u.UnmarshalText([]byte(s))
}

// textMoney is shaped like github.com/shopspring/decimal's Decimal: a struct
// without exported fields that writes and reads itself as text.
type textMoney struct {
	cents *big.Int
}

func money(cents int64) textMoney { return textMoney{cents: big.NewInt(cents)} }

func (m textMoney) String() string {
	if m.cents == nil {
		return "0.00"
	}
	return new(big.Rat).SetFrac(m.cents, big.NewInt(100)).FloatString(2)
}

func (m textMoney) MarshalText() ([]byte, error) { return []byte(m.String()), nil }

func (m *textMoney) UnmarshalText(b []byte) error {
	r, ok := new(big.Rat).SetString(string(b))
	if !ok {
		return fmt.Errorf("%q is no amount", b)
	}
	r.Mul(r, big.NewRat(100, 1))
	m.cents = new(big.Int).Quo(r.Num(), r.Denom())
	return nil
}

func (m textMoney) Value() (sqldriver.Value, error) { return m.String(), nil }

func (m *textMoney) Scan(src any) error {
	switch v := src.(type) {
	case string:
		return m.UnmarshalText([]byte(v))
	case float64:
		return m.UnmarshalText([]byte(strconv.FormatFloat(v, 'f', 2, 64)))
	}
	return fmt.Errorf("can't scan %T as an amount", src)
}

var lampSKU = textUUID{0x7d, 0x3f, 0x7a, 0x52, 0x0d, 0x4e, 0x4c, 0x55, 0x9a, 0x8e, 0x2f, 0x1b, 0x0c, 0x6d, 0x9e, 0x11}

// The model codec wrote a value it can't see into, which writes itself as
// text, as what reflection found: a uuid as sixteen numbers, an amount as
// nothing at all; and it couldn't read their text back. Each is now its text,
// one value, as a value, a pointer and a list.
func TestTextTypesAreTheirText(t *testing.T) {
	type model struct {
		ID      textUUID
		Price   textMoney
		Owner   *textUUID
		Nobody  *textUUID
		Batches []textUUID
	}
	ctx := context.Background()
	sku := lampSKU
	values, err := form.ParseTypeToValues(ctx, &model{ID: sku, Price: money(4250), Owner: &sku, Batches: []textUUID{sku, {}}})
	if err != nil {
		t.Fatal(err)
	}
	want := url.Values{
		"ID": {sku.String()}, "Price": {"42.50"}, "Owner": {sku.String()}, "Nobody": {""},
		"Batches": {sku.String(), "00000000-0000-0000-0000-000000000000"},
	}
	if !reflect.DeepEqual(values, want) {
		t.Fatalf("written %v\nwant %v", values, want)
	}

	decoded, err := form.FormValuesToType[model](ctx, url.Values{"ID": {sku.String()}, "Price": {"19.99"}, "Owner": {sku.String()}, "Nobody": {""}, "Batches": {sku.String()}})
	if err != nil {
		t.Fatal(err)
	}
	if decoded.ID != sku || decoded.Price.String() != "19.99" || decoded.Owner == nil || *decoded.Owner != sku || decoded.Nobody != nil || !reflect.DeepEqual(decoded.Batches, []textUUID{sku}) {
		t.Fatalf("read %+v", decoded)
	}
}

type pricedLamp struct {
	ID    uint
	Name  string
	SKU   textUUID
	Price textMoney
}

func (m pricedLamp) GetID() string { return strconv.FormatUint(uint64(m.ID), 10) }

// A form on such values showed them empty, and a save that left the price
// alone stored a price of zero: the form read nothing back for it.
func TestFormKeepsAndSavesTextTypes(t *testing.T) {
	stored := pricedLamp{ID: 1, Name: "Lamp", SKU: lampSKU, Price: money(4250)}
	rows := []pricedLamp{stored}
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&pricedLamp{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&stored).Error; err != nil {
		t.Fatal(err)
	}
	stores := map[string]struct {
		driver irdriver.IDriver[pricedLamp]
		read   func() pricedLamp
	}{
		"slice driver": {slicedriver.New(&rows, nil), func() pricedLamp { return rows[0] }},
		"GORM driver with SQLite": {gormdriver.New[pricedLamp](db), func() pricedLamp {
			var row pricedLamp
			if err := db.First(&row, 1).Error; err != nil {
				t.Fatal(err)
			}
			return row
		}},
	}
	for name, store := range stores {
		t.Run(name, func(t *testing.T) {
			shown := editPricedLamp(t, store.driver, nil)
			if shown["SKU"] != lampSKU.String() || shown["Price"] != "42.50" {
				t.Fatalf("the form shows %v, want the SKU and the price", shown)
			}
			// The browser sends the fields the user left alone as they were shown.
			editPricedLamp(t, store.driver, url.Values{"Name": {"Desk lamp"}, "SKU": {shown["SKU"]}, "Price": {shown["Price"]}}, "Name")
			if saved := store.read(); saved.Name != "Desk lamp" || saved.SKU != lampSKU || saved.Price.String() != "42.50" {
				t.Fatalf("saved %v %v %v, want the new name and the price and SKU unchanged", saved.Name, saved.SKU, saved.Price)
			}
			editPricedLamp(t, store.driver, url.Values{"Name": {"Desk lamp"}, "SKU": {shown["SKU"]}, "Price": {"19.99"}}, "Price")
			if saved := store.read(); saved.Price.String() != "19.99" {
				t.Fatalf("saved a price of %v, want 19.99", saved.Price)
			}
		})
	}
}

// editPricedLamp loads the lamp's edit form, returns what its fields show, and
// saves values into it when given some, of which the user touched those named.
func editPricedLamp(t *testing.T, d irdriver.IDriver[pricedLamp], values url.Values, touched ...string) map[string]string {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[pricedLamp]()
	viewdefaults.RegisterDefaultViews()
	definition := form.New[pricedLamp](d).ID("lamp").Operation("edit").Schema(
		[]field.IFormFieldResolvable[pricedLamp]{
			fields.NewInput[pricedLamp]("Name"),
			fields.NewInput[pricedLamp]("SKU"),
			fields.NewInput[pricedLamp]("Price"),
		}...,
	)
	resolvable := form.NewFormResolvable("lamp/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	initial := httptest.NewRequest(http.MethodGet, "/lamp/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	shown := map[string]string{}
	for _, f := range checkpoint.FieldsArr {
		if value := f.GetValue(); len(value) > 0 {
			shown[f.GetFormName()] = value[0]
		}
	}
	if values != nil {
		request := statefulFormRequest[pricedLamp](t, http.MethodPost, "/lamp/1/form/action?feid=lamp", checkpoint, cookies, "", values, touched, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/lamp/1/edit")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("save: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
		}
	}
	return shown
}
