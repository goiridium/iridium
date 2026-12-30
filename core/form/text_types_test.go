package form_test

import (
	"context"
	sqldriver "database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core"
	irdriver "github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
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

// editPricedLamp is editRecord on the lamp's name, SKU and price, for a save
// that must succeed.
func editPricedLamp(t *testing.T, d irdriver.IDriver[pricedLamp], values url.Values, touched ...string) map[string]string {
	t.Helper()
	shown, status := editRecord(t, d, []string{"Name", "SKU", "Price"}, values, touched...)
	if values != nil && status != http.StatusOK {
		t.Fatalf("save: status %d", status)
	}
	return shown
}

// editRecord loads the edit form of record 1, with an input for each field
// named, and returns what its fields show. Given values, it saves them, of
// which the user touched those named, and returns the save's status too.
func editRecord[T core.Model](t *testing.T, d irdriver.IDriver[T], names []string, values url.Values, touched ...string) (map[string]string, int) {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[T]()
	viewdefaults.RegisterDefaultViews()
	inputs := make([]field.IFormFieldResolvable[T], len(names))
	for i, name := range names {
		inputs[i] = fields.NewInput[T](name)
	}
	definition := form.New[T](d).ID("lamp").Operation("edit").Schema(inputs...)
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
	if values == nil {
		return shown, 0
	}
	request := statefulFormRequest[T](t, http.MethodPost, "/lamp/1/form/action?feid=lamp", checkpoint, cookies, "", values, touched, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/lamp/1/edit")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return shown, response.Code
}

// jsonDoc is shaped like gorm.io/datatypes' JSON: raw JSON in a byte slice,
// with JSON methods and no text ones.
type jsonDoc json.RawMessage

func (j jsonDoc) MarshalJSON() ([]byte, error) { return json.RawMessage(j).MarshalJSON() }

func (j *jsonDoc) UnmarshalJSON(b []byte) error {
	*j = append((*j)[:0], b...)
	return nil
}

func (j jsonDoc) Value() (sqldriver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return string(j), nil
}

func (j *jsonDoc) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*j = nil
	case string:
		*j = jsonDoc(v)
	case []byte:
		*j = append((*j)[:0], v...)
	default:
		return fmt.Errorf("can't scan %T as JSON", src)
	}
	return nil
}

// jsonSheet is shaped like gorm.io/datatypes' JSONType: a struct the codec
// can't see into, holding a value that writes itself as JSON.
type jsonSheet struct {
	data map[string]int
}

func (s jsonSheet) MarshalJSON() ([]byte, error) { return json.Marshal(s.data) }

func (s *jsonSheet) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, &s.data) }

// jsonMap is shaped like gorm.io/datatypes' JSONMap: a map of any with JSON
// methods, which reads a long number from the database whole and from JSON as a
// float64.
type jsonMap map[string]any

func (m jsonMap) MarshalJSON() ([]byte, error) { return json.Marshal(map[string]any(m)) }

func (m *jsonMap) UnmarshalJSON(b []byte) error {
	read := map[string]any{}
	err := json.Unmarshal(b, &read)
	*m = read
	return err
}

func (m jsonMap) Value() (sqldriver.Value, error) {
	if m == nil {
		return nil, nil
	}
	b, err := m.MarshalJSON()
	return string(b), err
}

func (m *jsonMap) Scan(src any) error {
	var stored string
	switch v := src.(type) {
	case nil:
		*m = nil
		return nil
	case string:
		stored = v
	case []byte:
		stored = string(v)
	default:
		return fmt.Errorf("can't scan %T as a JSON map", src)
	}
	read := map[string]any{}
	decoder := json.NewDecoder(strings.NewReader(stored))
	decoder.UseNumber()
	err := decoder.Decode(&read)
	*m = read
	return err
}

// GormDataType gives GORM a column type, which it can't work out from a map.
func (jsonMap) GormDataType() string { return "text" }

// jsonLabels has the same methods, but the codec can write and read its
// entries, each under its own key.
type jsonLabels map[string]string

func (m jsonLabels) MarshalJSON() ([]byte, error) { return json.Marshal(map[string]string(m)) }

func (m *jsonLabels) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, (*map[string]string)(m))
}

// A value that writes itself as a JSON document, which the codec can't see
// into, was written as what reflection found inside it: a document as one
// number for each of its bytes. Each is now its JSON text, one value; a
// document with nothing in it is no value, not "null"; and text that isn't
// JSON is refused, as encoding/json refuses it.
func TestJSONDocumentsAreTheirJSON(t *testing.T) {
	type model struct {
		Specs  jsonDoc
		Empty  jsonDoc
		Raw    json.RawMessage
		Sheet  jsonSheet
		Meta   jsonMap
		None   jsonMap
		Labels jsonLabels
	}
	ctx := context.Background()
	values, err := form.ParseTypeToValues(ctx, &model{
		Specs: jsonDoc(`{"watts": 9}`), Raw: json.RawMessage(`[1,2]`), Sheet: jsonSheet{data: map[string]int{"rows": 2}},
		Meta: jsonMap{"box": map[string]any{"cm": 40}, "tags": []any{"new", true}}, Labels: jsonLabels{"colour": "red"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := url.Values{
		"Specs": {`{"watts": 9}`}, "Empty": {""}, "Raw": {"[1,2]"}, "Sheet": {`{"rows":2}`},
		"Meta": {`{"box":{"cm":40},"tags":["new",true]}`}, "None": {""}, "Labels[colour]": {"red"},
	}
	if !reflect.DeepEqual(values, want) {
		t.Fatalf("written %v\nwant %v", values, want)
	}

	decoded, err := form.FormValuesToType[model](ctx, url.Values{
		"Specs": {`{"watts": 12}`}, "Empty": {""}, "Raw": {"[3]"}, "Sheet": {`{"rows":4}`},
		"Meta": {`{"box":{"cm":50}}`}, "None": {""}, "Labels[colour]": {"blue"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(decoded.Specs) != `{"watts": 12}` || decoded.Empty != nil || string(decoded.Raw) != "[3]" || decoded.Sheet.data["rows"] != 4 {
		t.Fatalf("read %+v", decoded)
	}
	if !reflect.DeepEqual(decoded.Meta, jsonMap{"box": map[string]any{"cm": 50.0}}) || decoded.None != nil || decoded.Labels["colour"] != "blue" {
		t.Fatalf("read %+v", decoded)
	}
	if _, err := form.FormValuesToType[model](ctx, url.Values{"Specs": {`{"watts": 12`}}); err == nil {
		t.Fatal("read text that isn't JSON into a document")
	}
}

type specSheet struct {
	ID    uint
	Name  string
	Specs jsonDoc
	Notes jsonDoc
	Meta  jsonMap
}

func (m specSheet) GetID() string { return strconv.FormatUint(uint64(m.ID), 10) }

// A form on a JSON document showed its first byte, and every save failed,
// even one that left the document alone: the form held a value for each byte.
func TestFormKeepsAndSavesJSONDocuments(t *testing.T) {
	// 2^53 + 1, the first whole number a float64 can't hold.
	const meta = `{"maker":9007199254740993}`
	stored := specSheet{ID: 1, Name: "Lamp", Specs: jsonDoc(`{"watts": 9}`), Meta: jsonMap{"maker": int64(9007199254740993)}}
	rows := []specSheet{stored}
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&specSheet{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&stored).Error; err != nil {
		t.Fatal(err)
	}
	stores := map[string]struct {
		driver irdriver.IDriver[specSheet]
		read   func() specSheet
	}{
		"slice driver": {slicedriver.New(&rows, nil), func() specSheet { return rows[0] }},
		"GORM driver with SQLite": {gormdriver.New[specSheet](db), func() specSheet {
			var row specSheet
			if err := db.First(&row, 1).Error; err != nil {
				t.Fatal(err)
			}
			return row
		}},
	}
	names := []string{"Name", "Specs", "Notes", "Meta"}
	written := func(m jsonMap) string {
		b, err := m.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for name, store := range stores {
		t.Run(name, func(t *testing.T) {
			shown, _ := editRecord(t, store.driver, names, nil)
			if shown["Specs"] != `{"watts": 9}` || shown["Notes"] != "" || shown["Meta"] != meta {
				t.Fatalf("the form shows %v, want the two documents and no notes", shown)
			}
			// The browser sends the fields the user left alone as they were shown.
			if _, status := editRecord(t, store.driver, names, url.Values{"Name": {"Desk lamp"}, "Specs": {shown["Specs"]}, "Notes": {""}, "Meta": {shown["Meta"]}}, "Name"); status != http.StatusOK {
				t.Fatalf("a save of the name answered %d", status)
			}
			if saved := store.read(); saved.Name != "Desk lamp" || string(saved.Specs) != `{"watts": 9}` || saved.Notes != nil {
				t.Fatalf("saved %q %q %q, want the new name, the document unchanged and no notes", saved.Name, saved.Specs, saved.Notes)
			}
			if saved := store.read(); written(saved.Meta) != meta {
				t.Fatalf("a save of the name changed the map to %s, want %s", written(saved.Meta), meta)
			}
			if _, status := editRecord(t, store.driver, names, url.Values{"Name": {"Desk lamp"}, "Specs": {`{"watts": 12}`}, "Notes": {""}, "Meta": {`{"maker":7}`}}, "Specs", "Meta"); status != http.StatusOK {
				t.Fatalf("a save of a new document answered %d", status)
			}
			if saved := store.read(); string(saved.Specs) != `{"watts": 12}` || written(saved.Meta) != `{"maker":7}` {
				t.Fatalf("saved %q and %s, want the new documents", saved.Specs, written(saved.Meta))
			}
			for path, refused := range map[string]string{"Specs": `{"watts": `, "Meta": `["no map"]`} {
				values := url.Values{"Name": {"Desk lamp"}, "Specs": {`{"watts": 12}`}, "Notes": {""}, "Meta": {`{"maker":7}`}}
				values.Set(path, refused)
				if _, status := editRecord(t, store.driver, names, values, path); status == http.StatusOK {
					t.Fatalf("a save of %s in %s succeeded", refused, path)
				}
			}
			if saved := store.read(); string(saved.Specs) != `{"watts": 12}` || written(saved.Meta) != `{"maker":7}` {
				t.Fatalf("after the refused saves the documents are %q and %s", saved.Specs, written(saved.Meta))
			}
			if _, status := editRecord(t, store.driver, names, url.Values{"Name": {"Desk lamp"}, "Specs": {`{"watts": 12}`}, "Notes": {""}, "Meta": {""}}, "Meta"); status != http.StatusOK {
				t.Fatalf("a save of an emptied map answered %d", status)
			}
			if saved := store.read(); saved.Meta != nil {
				t.Fatalf("saved %s for an emptied map, want none", written(saved.Meta))
			}
		})
	}
}

type cabinet struct {
	ID      uint
	Name    string
	Drawers []drawer
}

func (c cabinet) GetID() string { return strconv.FormatUint(uint64(c.ID), 10) }

type drawer struct {
	ID        uint
	CabinetID uint
	Name      string
	Meta      jsonMap
}

// Any save of a form rewrote the JSON documents in its repeaters' rows, though
// nobody had touched them: each was read back from its text, which rounds a
// long number. A row keeps the document it is stored with, wherever it moved.
func TestRowsKeepAndSaveTheirJSONDocuments(t *testing.T) {
	// 2^53 + 1 and 2^53 + 3, whole numbers a float64 can't hold.
	const upper, lower = `{"maker":9007199254740993}`, `{"maker":9007199254740995}`
	stored := cabinet{ID: 1, Name: "Oak", Drawers: []drawer{
		{ID: 1, CabinetID: 1, Name: "upper", Meta: jsonMap{"maker": int64(9007199254740993)}},
		{ID: 2, CabinetID: 1, Name: "lower", Meta: jsonMap{"maker": int64(9007199254740995)}},
	}}
	stores := map[string]func(t *testing.T) (irdriver.IDriver[cabinet], func() cabinet){
		"slice driver": func(*testing.T) (irdriver.IDriver[cabinet], func() cabinet) {
			rows := []cabinet{stored}
			return slicedriver.New(&rows, nil), func() cabinet { return rows[0] }
		},
		"GORM driver with SQLite": func(t *testing.T) (irdriver.IDriver[cabinet], func() cabinet) {
			db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
			if err != nil {
				t.Fatal(err)
			}
			row := stored
			row.Drawers = slices.Clone(stored.Drawers)
			if err := errors.Join(db.AutoMigrate(&cabinet{}, &drawer{}), db.Create(&row).Error); err != nil {
				t.Fatal(err)
			}
			return gormdriver.New[cabinet](db), func() (saved cabinet) {
				if err := db.Preload("Drawers").First(&saved, 1).Error; err != nil {
					t.Fatal(err)
				}
				return saved
			}
		},
	}
	for name, test := range map[string]struct {
		changes  url.Values
		commands func(rows []string) []formstate.StructuralCommand
		want     map[string]string // each drawer's document, by its name
	}{
		"a save of the cabinet's name": {
			changes: url.Values{"Name": {"Pine"}},
			want:    map[string]string{"upper": upper, "lower": lower},
		},
		"a save of a drawer's name": {
			changes: url.Values{"Drawers[1].Name": {"bottom"}},
			want:    map[string]string{"upper": upper, "bottom": lower},
		},
		"a save of a drawer's document": {
			changes: url.Values{"Drawers[1].Meta": {`{"maker":7}`}},
			want:    map[string]string{"upper": upper, "lower": `{"maker":7}`},
		},
		"the drawers swapped": {
			commands: func(rows []string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{{Type: formstate.StructuralCommandReorder, Path: "Drawers", Order: []string{rows[1], rows[0]}}}
			},
			want: map[string]string{"upper": upper, "lower": lower},
		},
		"the first drawer removed": {
			commands: func(rows []string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{{Type: formstate.StructuralCommandRemove, Path: "Drawers", ItemID: rows[0]}}
			},
			want: map[string]string{"lower": lower},
		},
	} {
		for store, open := range stores {
			t.Run(name+" with the "+store, func(t *testing.T) {
				configureStatefulForms(t)
				batch.RegisterUserType[cabinet]()
				viewdefaults.RegisterDefaultViews()
				driver, read := open(t)
				definition := form.New[cabinet](driver).ID("cabinet").Operation("edit").Schema(
					fields.NewInput[cabinet]("Name"),
					repeater.NewRepeater[cabinet]("Drawers").Deletable().Reorderable().
						Schema(fields.NewInput[cabinet]("Name"), fields.NewTextArea[cabinet]("Meta")),
				)
				mux := http.NewServeMux()
				form.RegisterRoutes(form.NewFormResolvable("cabinets/{id}", definition), wrapper.NewGeneralMux(mux))
				page, cookies := fillForm(t, mux, "/cabinets/1/form")
				values := browserValues(t, page)
				for name, value := range test.changes {
					values[name] = value
				}
				if test.commands != nil {
					rows := regexp.MustCompile(`data-repeater-item-id="([^"]+)"`).FindAllStringSubmatch(page, -1)
					meta, err := json.Marshal(formstate.SubmissionMeta{
						Version: formstate.SubmissionMetaProtocolVersion, Commands: test.commands([]string{rows[0][1], rows[1][1]}),
					})
					if err != nil {
						t.Fatal(err)
					}
					values.Set(form.MetaFieldName, string(meta))
				}
				response := postForm(mux, "/cabinets/1/form/action?feid=cabinet", "/cabinets/1/edit", values, cookies, "")
				if response.Code != http.StatusOK {
					t.Fatalf("the save answered %d (%s)", response.Code, firstBodyLine(response.Body.String()))
				}
				got := map[string]string{}
				for _, row := range read().Drawers {
					written, err := row.Meta.MarshalJSON()
					if err != nil {
						t.Fatal(err)
					}
					got[row.Name] = string(written)
				}
				if !maps.Equal(got, test.want) {
					t.Errorf("the drawers' documents are now %v, want %v", got, test.want)
				}
			})
		}
	}
}
