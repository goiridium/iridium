package formworkflows_test

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/internal/apptest"
)

// ware has columns whose defaults differ from what its form shows for a field
// that holds nothing.
type ware struct {
	ID       int `gorm:"primaryKey"`
	Name     string
	Active   bool  `gorm:"default:true"`
	Listed   *bool `gorm:"default:true"`
	Checked  sql.NullBool
	Stock    int `gorm:"default:5"`
	Reserve  int `gorm:"default:3"`
	Rating   int `gorm:"default:null"`
	Kind     int `gorm:"default:1"`
	Volume   int `gorm:"default:50"`
	Loudness *int
	Locked   bool `gorm:"default:true"`
	Flag     int
	Sizes    []wareSize `gorm:"foreignKey:WareID"`
}

type wareSize struct {
	ID     int `gorm:"primaryKey"`
	WareID int
	Name   string
	Sold   bool `gorm:"default:true"`
	Count  int  `gorm:"default:4"`
}

func (w ware) GetID() string { return strconv.Itoa(w.ID) }

func (w *ware) SetID(id string) { w.ID, _ = strconv.Atoi(id) }

type wareField = field.IFormFieldResolvable[ware]

func wareFields() []wareField {
	return []wareField{
		fields.NewInput[ware]("Name"),
		fields.NewSwitch[ware]("Active"),
		fields.NewSwitch[ware]("Listed"),
		fields.NewSwitch[ware]("Checked"),
		fields.NewInput[ware]("Stock"),
		fields.NewInput[ware]("Reserve"),
		fields.NewInput[ware]("Rating"),
		fields.NewSelect[ware]("Kind").OptionsUnordered(map[string]string{"0": "None", "1": "Some"}),
		fields.NewRange[ware]("Volume").Max(100),
		fields.NewRange[ware]("Loudness").Min(10).Max(100),
		fields.NewSwitch[ware]("Locked").Disabled(),
		fields.NewSwitch[ware]("Flag"),
		repeater.NewRepeater[ware]("Sizes").Schema(
			fields.NewInput[ware]("Name"),
			fields.NewSwitch[ware]("Sold"),
			fields.NewInput[ware]("Count"),
		),
	}
}

func wareDB(t *testing.T) (*gorm.DB, func() string) {
	t.Helper()
	configureStatefulForms(t)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&ware{}, &wareSize{}); err != nil {
		t.Fatal(err)
	}
	return db, func() string {
		t.Helper()
		var stored []map[string]any
		if err := db.Table("wares").Order("id").Find(&stored).Error; err != nil {
			t.Fatal(err)
		}
		var shown []string
		for _, w := range stored {
			line := ""
			for _, column := range []string{"name", "active", "listed", "stock", "reserve", "rating", "kind", "volume", "loudness", "locked", "flag"} {
				line += fmt.Sprintf(" %s=%v", column, w[column])
			}
			var sizes []wareSize
			if err := db.Where("ware_id = ?", w["id"]).Order("id").Find(&sizes).Error; err != nil {
				t.Fatal(err)
			}
			for _, size := range sizes {
				line += fmt.Sprintf(" [%s sold=%t count=%d]", size.Name, size.Sold, size.Count)
			}
			shown = append(shown, strings.TrimSpace(line))
		}
		return strings.Join(shown, "\n")
	}
}

// openWare opens a form of wares at path, whose record is the one in its route
// if it names one.
func openWare(t *testing.T, def *form.FormDefinitionResolvable[ware], operation, route, path string) *openForm {
	t.Helper()
	mux := http.NewServeMux()
	app, err := iridium.NewApp(apptest.Config())
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterPanels(panel.New(mux).ID("p").Path("p").PanelItems(resource.New[ware]("Wares").Pages(
		pages.NewPanelFormPage[ware](operation, route, def.ID("ware").RerenderAfterSubmit()).Operation(operation),
	))).Initialize(mux)
	return open(t, mux, "/p/wares/"+path)
}

func wantWares(t *testing.T, stored func() string, want ...string) {
	t.Helper()
	if got, want := stored(), strings.Join(want, "\n"); got != want {
		t.Errorf("stored:\n%s\nwant:\n%s", got, want)
	}
}

func addSize(f *openForm) {
	f.t.Helper()
	f.take(f.post("/form/live", nil, formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "Sizes"}))
}

// A new record holds what its form showed: a switch left off is stored as off
// and a typed 0 as 0, whatever default the column has. A field left empty gets
// the column's default, and so does one the user can't change.
func TestANewRecordIsStoredAsItsFormShowsIt(t *testing.T) {
	db, stored := wareDB(t)
	f := openWare(t, form.New[ware](gormdriver.New[ware](db)).Schema(wareFields()...), "create", "create", "create")
	addSize(f)
	addSize(f)
	f.save(url.Values{
		"Name": {"cup"}, "Stock": {"0"}, "Rating": {"0"}, "Kind": {"0"},
		"Sizes[0].Name": {"S"}, "Sizes[0].Count": {"0"}, "Sizes[1].Name": {"M"}, "Sizes[1].Sold": {"true", "false"},
	})
	wantWares(t, stored, "name=cup active=0 listed=0 stock=0 reserve=3 rating=0 kind=0 volume=0 loudness=10 locked=1 flag=0 [S sold=false count=0] [M sold=true count=4]")
}

// Saving a stored record leaves a NULL that nobody touched, though its switch
// shows off and its slider its least value. A row added to it is new.
func TestAnEditKeepsTheNullsNobodyTouched(t *testing.T) {
	db, stored := wareDB(t)
	if err := db.Exec("INSERT INTO wares (id, name, rating, flag, listed) VALUES (1, 'cup', 2, 0, NULL)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO ware_sizes (ware_id, name) VALUES (1, 'S')").Error; err != nil {
		t.Fatal(err)
	}
	f := openWare(t, form.New[ware](gormdriver.New[ware](db)).Schema(wareFields()...), "edit", "{id}/edit", "1/edit")
	addSize(f)
	f.save(url.Values{"Name": {"mug"}, "Sizes[1].Name": {"M"}, "Sizes[1].Count": {"0"}})
	wantWares(t, stored, "name=mug active=1 listed=<nil> stock=5 reserve=3 rating=2 kind=1 volume=50 loudness=<nil> locked=1 flag=0 [S sold=true count=4] [M sold=false count=0]")
}

// A model from FillModel that the form will create is stored as it is shown. In
// one that is stored already, or that the Action stores itself, a nil that
// nobody touched stays.
func TestAFilledModelIsStoredAsItIsShownWhenItIsNew(t *testing.T) {
	show := func(w *ware) string {
		if w == nil {
			return "nothing"
		}
		listed, checked, loudness := "nil", "nil", "nil"
		if w.Listed != nil {
			listed = strconv.FormatBool(*w.Listed)
		}
		if w.Checked.Valid {
			checked = strconv.FormatBool(w.Checked.Bool)
		}
		if w.Loudness != nil {
			loudness = strconv.Itoa(*w.Loudness)
		}
		return fmt.Sprintf("%s listed=%s checked=%s loudness=%s", w.Name, listed, checked, loudness)
	}
	for _, test := range []struct {
		name   string
		driven bool
		filled ware
		want   string
	}{
		{"a new one", true, ware{Kind: 1}, "mug listed=false checked=false loudness=10"},
		{"a stored one", true, ware{ID: 7, Kind: 1}, "mug listed=nil checked=nil loudness=nil"},
		{"one with no driver", false, ware{Kind: 1}, "mug listed=nil checked=nil loudness=nil"},
	} {
		t.Run(test.name, func(t *testing.T) {
			db, _ := wareDB(t)
			var d driver.IDriver[ware]
			if test.driven {
				d = gormdriver.New[ware](db)
			}
			var model *ware
			def := form.New[ware](d).Schema(wareFields()...).
				FillModel(func(*ctxform.FormSubmit[ware]) (*ware, error) { filled := test.filled; return &filled, nil }).
				Action(func(ctx *ctxform.FormSubmit[ware]) (err error) { model, err = ctx.FormModel(); return err })
			openWare(t, def, "create", "create", "create").save(url.Values{"Name": {"mug"}})
			if got := show(model); got != test.want {
				t.Errorf("the form's model is %s, want %s", got, test.want)
			}
		})
	}
}

// A field the user can't change isn't theirs to choose, though its value is
// written back: one that shows off because nothing set it gets the column's
// default, and one that the app set to off is stored as off.
func TestAReadOnlySwitchIsStoredAsTheAppSetIt(t *testing.T) {
	for name, test := range map[string]struct {
		active field.IFormFieldResolvable[ware]
		want   string
	}{
		"nothing set it":   {fields.NewSwitch[ware]("Active").ReadOnly().Dehydrated(), "active=1"},
		"set to off":       {fields.NewSwitch[ware]("Active").ReadOnly().Dehydrated().DefaultValue(false), "active=0"},
		"not written back": {fields.NewSwitch[ware]("Active").ReadOnly().DefaultValue(false), "active=1"},
	} {
		t.Run(name, func(t *testing.T) {
			db, stored := wareDB(t)
			def := form.New[ware](gormdriver.New[ware](db)).Schema(fields.NewInput[ware]("Name"), test.active)
			openWare(t, def, "create", "create", "create").save(url.Values{"Name": {"cup"}})
			wantWares(t, stored, "name=cup "+test.want+" listed=1 stock=5 reserve=3 rating=<nil> kind=1 volume=50 loudness=<nil> locked=1 flag=0")
		})
	}
}

// A field the user empties holds nothing, and not a 0 of theirs, so it gets the
// column's default like one that was empty from the start.
func TestAFieldTheUserEmptiesGetsTheColumnsDefault(t *testing.T) {
	db, stored := wareDB(t)
	def := form.New[ware](gormdriver.New[ware](db)).Schema(
		fields.NewInput[ware]("Name"),
		fields.NewInput[ware]("Stock").DefaultValue("7"),
		fields.NewInput[ware]("Reserve").DefaultValue("8"),
	)
	f := openWare(t, def, "create", "create", "create")
	f.take(f.live("Stock", ""))
	f.save(url.Values{"Name": {"cup"}, "Stock": {""}, "Reserve": {""}})
	wantWares(t, stored, "name=cup active=1 listed=1 stock=5 reserve=3 rating=<nil> kind=1 volume=50 loudness=<nil> locked=1 flag=0")
}

// A slider that a callback emptied shows its least value again, and is stored
// so.
func TestASliderThatWasEmptiedIsStoredAsItIsShown(t *testing.T) {
	db, stored := wareDB(t)
	def := form.New[ware](gormdriver.New[ware](db)).Schema(wareFields()...).FillState(func(ctx *ctxform.FormSubmit[ware]) error {
		return ctx.SetStateValue("Loudness", formstate.Null())
	})
	openWare(t, def, "create", "create", "create").save(url.Values{"Name": {"cup"}, "Kind": {"1"}})
	wantWares(t, stored, "name=cup active=0 listed=0 stock=5 reserve=3 rating=<nil> kind=1 volume=0 loudness=10 locked=1 flag=0")
}

// An Action that hands the form's model to the driver itself stores what the
// form showed too.
func TestAnActionThatCreatesTheRecordStoresWhatTheFormShows(t *testing.T) {
	db, stored := wareDB(t)
	def := form.New[ware](gormdriver.New[ware](db)).Schema(wareFields()...).Action(func(ctx *ctxform.FormSubmit[ware]) error {
		model, err := ctx.FormModel()
		if err != nil {
			return err
		}
		model.Name = strings.ToUpper(model.Name)
		_, err = ctx.Driver.Create(ctx.Request.Context(), model)
		return err
	})
	openWare(t, def, "create", "create", "create").save(url.Values{"Name": {"cup"}, "Stock": {"0"}, "Kind": {"1"}})
	wantWares(t, stored, "name=CUP active=0 listed=0 stock=0 reserve=3 rating=<nil> kind=1 volume=0 loudness=10 locked=1 flag=0")
}

// A new record's rules and callbacks go by the value a slider or a switch
// shows, though the user left it alone.
func TestRulesSeeTheValueAnUntouchedFieldShows(t *testing.T) {
	loudness := func() *fields.RangeResolvable[ware] { return fields.NewRange[ware]("Loudness").Min(10).Max(100) }
	for _, test := range []struct {
		what, name string
		field      wareField
		want       string
	}{
		{"a slider", "Loudness", loudness(), "10"},
		{"a required slider", "Loudness", loudness().Required(), "10"},
		{"a slider with a default", "Loudness", loudness().DefaultValue(30), "30"},
		{"a slider below its rule", "Loudness", loudness().Rules(rules.NumberBetween(20, 100)), "refused"},
		{"a switch", "Active", fields.NewSwitch[ware]("Active"), "false"},
		{"a required switch", "Active", fields.NewSwitch[ware]("Active").Required(), "false"},
		{"a switch to be accepted", "Active", fields.NewSwitch[ware]("Active").Rules(rules.Accepted()), "refused"},
		{"a switch the model has no field for", "SendEmail", fields.NewSwitch[ware]("SendEmail"), "false"},
		{"a switch the model can't hold", "Flag", fields.NewSwitch[ware]("Flag"), "nothing"},
	} {
		t.Run(test.what, func(t *testing.T) {
			db, _ := wareDB(t)
			got := "refused"
			def := form.New[ware](gormdriver.New[ware](db)).Schema(fields.NewInput[ware]("Name"), test.field).
				Action(func(ctx *ctxform.FormSubmit[ware]) error {
					got = "nothing"
					if value, ok := ctx.State().Get(test.name); ok {
						got = strings.Join(value.Values(), "|")
					}
					_, err := ctx.Save()
					return err
				})
			response := openWare(t, def, "create", "create", "create").save(url.Values{"Name": {"cup"}})
			if got != test.want {
				t.Errorf("the Action saw %s, want %s (status %d)", got, test.want, response.Code)
			}
		})
	}
}
