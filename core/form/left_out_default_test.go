package form_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/network/wrapper"
)

type leftOutModel struct {
	ID     uint
	Title  string
	Status string
	Colour string
	Days   []string
	Dates  []time.Time
	Lines  []leftOutLine
}

type leftOutLine struct {
	Kind string
}

type leftOutField = field.IFormFieldResolvable[leftOutModel]

var leftOutOptions = []collections.Pair[string, string]{{Key: "mon", Value: "Monday"}, {Key: "tue", Value: "Tuesday"}}

// leftOutForm serves the form for a new record, stored in rows, at
// /left-out/form, or for the one in rows at /left-out/1/form. Its first field
// is the live input Title.
func leftOutForm(t *testing.T, rows *[]leftOutModel, schema ...leftOutField) http.Handler {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[leftOutModel]()
	viewdefaults.RegisterDefaultViews()
	route, operation := "left-out", "create"
	if len(*rows) > 0 {
		route, operation = "left-out/{id}", "edit"
	}
	resolvable := form.NewFormResolvable(route, form.New[leftOutModel](slicedriver.New(rows, nil)).ID("left-out").Operation(operation).
		Schema(append([]leftOutField{fields.NewInput[leftOutModel]("Title").Live()}, schema...)...))
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	return mux
}

// addLine posts the form in body with a command that adds a row to Lines, to
// save it when saves is set.
func addLine(t *testing.T, mux http.Handler, path, body string, cookies []*http.Cookie, saves bool) *httptest.ResponseRecorder {
	t.Helper()
	meta, err := json.Marshal(formstate.SubmissionMeta{
		Version:  formstate.SubmissionMetaProtocolVersion,
		Commands: []formstate.StructuralCommand{{Type: formstate.StructuralCommandAdd, Path: "Lines"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	values := browserValues(t, body)
	values.Set(form.MetaFieldName, string(meta))
	if saves {
		return postForm(mux, path+"/form/action?feid=left-out", path+"/edit", values, cookies, "")
	}
	return postForm(mux, path+"/form/live?feid=left-out", path+"/edit", values, cookies, "Lines")
}

// shownMessage is the validation message the page shows on a control's field.
func shownMessage(t *testing.T, page, control string) string {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(doc.Find("#" + fieldutil.SanitizeNameToID(control) + "-error").Text())
}

// shownValue is what the page submits for a control, "" when that is nothing.
func shownValue(t *testing.T, page, control string) string {
	t.Helper()
	return strings.Join(browserValues(t, page)[control], ",")
}

// A control that sends nothing when it is empty is saved empty when it is left
// out, but its rules ran on the field's default: a Required one passed, and the
// record was stored without it.
func TestARequiredFieldLeftOutIsRefusedWithADefaultToo(t *testing.T) {
	day := time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		field   leftOutField
		control string
		stored  leftOutModel
	}{
		"select": {
			fields.NewSelect[leftOutModel]("Status").Options(leftOutOptions).Required().DefaultValue("mon"),
			"Status", leftOutModel{Status: "mon"},
		},
		"native select": {
			fields.NewSelect[leftOutModel]("Status").Native().Options(leftOutOptions).Required().DefaultValue("mon"),
			"Status", leftOutModel{Status: "mon"},
		},
		"multiple select": {
			fields.NewSelect[leftOutModel]("Days").Multiple().Options(leftOutOptions).Required().DefaultValueAs([]string{"mon", "tue"}),
			"Days", leftOutModel{Days: []string{"mon", "tue"}},
		},
		"radio": {
			fields.NewRadio[leftOutModel]("Status").Options(leftOutOptions).Required().DefaultValue("mon"),
			"Status", leftOutModel{Status: "mon"},
		},
		"checkboxes": {
			fields.NewRadio[leftOutModel]("Days").Multiple().Options(leftOutOptions).Required().DefaultValueAs([]string{"mon", "tue"}),
			"Days", leftOutModel{Days: []string{"mon", "tue"}},
		},
		"colour": {
			fields.NewColor[leftOutModel]("Colour").Required().DefaultValue("#ff0000"),
			"Colour", leftOutModel{Colour: "#ff0000"},
		},
		"several dates": {
			fields.NewTime[leftOutModel]("Dates").Multiple().Required().DefaultValueAs([]time.Time{day}),
			"Dates", leftOutModel{Dates: []time.Time{day}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			var rows []leftOutModel
			mux := leftOutForm(t, &rows, tc.field)
			page, cookies := fillForm(t, mux, "/left-out/form")
			shown := browserValues(t, page)[tc.control]
			if strings.Join(shown, "") == "" {
				t.Fatal("the new form doesn't show the default")
			}

			refused := changeFieldsOf(t, mux, "/left-out", "left-out", page, cookies, "", url.Values{"Title": {"Lamp"}, tc.control: nil})
			if refused.Code != http.StatusUnprocessableEntity || len(rows) != 0 {
				t.Fatalf("left out: status %d, saved %+v; want 422 and nothing saved", refused.Code, rows)
			}
			if shownMessage(t, refused.Body.String(), tc.control) == "" {
				t.Error("left out: no message on the field")
			}
			if got := shownValue(t, refused.Body.String(), tc.control); got != "" {
				t.Errorf("left out: the refused form shows %q, want the field empty", got)
			}

			saved := changeFieldsOf(t, mux, "/left-out", "left-out", refused.Body.String(), cookies, "", url.Values{tc.control: shown})
			want := tc.stored
			want.ID, want.Title = 1, "Lamp"
			if saved.Code != http.StatusOK || len(rows) != 1 || !reflect.DeepEqual(rows[0], want) {
				t.Fatalf("filled in: status %d, saved %+v; want 200 and %+v", saved.Code, rows, want)
			}
		})
	}
}

// An optional field may be left out. It is saved empty, and its rules see it
// so, not as the default that isn't saved.
func TestAnOptionalFieldLeftOutIsCheckedAndSavedEmpty(t *testing.T) {
	var checked []string
	record := &rules.Rule{ValidationCallback: func(_ ctxrules.ICtxRule, value []string) error {
		checked = append(checked, strings.Join(value, ","))
		return nil
	}}
	for name, tc := range map[string]struct {
		field   leftOutField
		control string
	}{
		"select":          {fields.NewSelect[leftOutModel]("Status").Options(leftOutOptions).DefaultValue("mon").Rules(record), "Status"},
		"multiple select": {fields.NewSelect[leftOutModel]("Days").Multiple().Min(0).Options(leftOutOptions).DefaultValueAs([]string{"mon"}).Rules(record), "Days"},
		"checkboxes":      {fields.NewRadio[leftOutModel]("Days").Multiple().Options(leftOutOptions).DefaultValueAs([]string{"mon"}).Rules(record), "Days"},
		"colour":          {fields.NewColor[leftOutModel]("Colour").DefaultValue("#ff0000").Rules(record), "Colour"},
	} {
		t.Run(name, func(t *testing.T) {
			var rows []leftOutModel
			mux := leftOutForm(t, &rows, tc.field)
			page, cookies := fillForm(t, mux, "/left-out/form")
			checked = nil
			saved := changeFieldsOf(t, mux, "/left-out", "left-out", page, cookies, "", url.Values{"Title": {"Lamp"}, tc.control: nil})
			if saved.Code != http.StatusOK || len(rows) != 1 || rows[0].Status+rows[0].Colour+strings.Join(rows[0].Days, "") != "" {
				t.Fatalf("status %d, saved %+v; want 200 and the field empty", saved.Code, rows)
			}
			if len(checked) == 0 || strings.Join(checked, "") != "" {
				t.Errorf("the rules saw %q, want the empty value that was saved", checked)
			}
		})
	}
}

// A row added to the open form takes the defaults and is saved with them. Once
// it is on the page, leaving out its field is refused like a stored row's.
func TestAFieldLeftOutOfAnAddedRowIsRefused(t *testing.T) {
	kind := func() leftOutField {
		return repeater.NewRepeater[leftOutModel]("Lines").Schema(
			fields.NewSelect[leftOutModel]("Kind").Options(leftOutOptions).Required().DefaultValue("mon"),
		)
	}
	stored := leftOutModel{ID: 1, Title: "Lamp", Lines: []leftOutLine{{Kind: "tue"}}}
	rows := []leftOutModel{stored}
	mux := leftOutForm(t, &rows, kind())
	page, cookies := fillForm(t, mux, "/left-out/1/form")
	added := addLine(t, mux, "/left-out/1", page, cookies, false)
	if got := shownValue(t, added.Body.String(), "Lines[1].Kind"); got != "mon" {
		t.Fatalf("the added row shows %q, want its default", got)
	}
	for _, control := range []string{"Lines[0].Kind", "Lines[1].Kind"} {
		refused := changeFieldsOf(t, mux, "/left-out/1", "left-out", added.Body.String(), cookies, "", url.Values{control: nil})
		if refused.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(rows[0], stored) {
			t.Errorf("%s left out: status %d, saved %+v; want 422 and the record as it was", control, refused.Code, rows[0])
		}
		if shownMessage(t, refused.Body.String(), control) == "" {
			t.Errorf("%s left out: no message on the field", control)
		}
	}

	rows = []leftOutModel{stored}
	mux = leftOutForm(t, &rows, kind())
	page, cookies = fillForm(t, mux, "/left-out/1/form")
	saved := addLine(t, mux, "/left-out/1", page, cookies, true)
	if want := []leftOutLine{{Kind: "tue"}, {Kind: "mon"}}; saved.Code != http.StatusOK || !reflect.DeepEqual(rows[0].Lines, want) {
		t.Errorf("a save that adds the row: status %d, lines %+v; want 200 and %+v", saved.Code, rows[0].Lines, want)
	}
}

// A browser sends nothing for a cleared colour or unticked checkboxes, and the
// next live update put their defaults back on the page.
func TestALiveUpdateLeavesAClearedFieldEmpty(t *testing.T) {
	var rows []leftOutModel
	mux := leftOutForm(t, &rows,
		fields.NewColor[leftOutModel]("Colour").DefaultValue("#ff0000"),
		fields.NewRadio[leftOutModel]("Days").Multiple().Options(leftOutOptions).Required().Live().DefaultValueAs([]string{"mon"}),
	)
	page, cookies := fillForm(t, mux, "/left-out/form")
	typed := changeFieldsOf(t, mux, "/left-out", "left-out", page, cookies, "Title", url.Values{"Title": {"Lamp"}, "Colour": nil})
	if got := shownValue(t, typed.Body.String(), "Colour"); typed.Code != http.StatusOK || got != "" {
		t.Errorf("status %d, the cleared colour shows %q; want 200 and no colour", typed.Code, got)
	}
	if got := shownValue(t, typed.Body.String(), "Days"); got != "mon" {
		t.Errorf("the days nobody changed show %q, want their default", got)
	}

	unticked := changeFieldsOf(t, mux, "/left-out", "left-out", typed.Body.String(), cookies, "Days", url.Values{"Days": nil})
	if got := shownValue(t, unticked.Body.String(), "Days"); got != "" || shownMessage(t, unticked.Body.String(), "Days") == "" {
		t.Errorf("the unticked days show %q and the message %q; want none ticked and that one is required",
			got, shownMessage(t, unticked.Body.String(), "Days"))
	}

	saved := changeFieldsOf(t, mux, "/left-out", "left-out", unticked.Body.String(), cookies, "", url.Values{"Days": {"tue"}})
	if want := (leftOutModel{ID: 1, Title: "Lamp", Days: []string{"tue"}}); saved.Code != http.StatusOK || len(rows) != 1 || !reflect.DeepEqual(rows[0], want) {
		t.Errorf("status %d, saved %+v; want 200 and %+v", saved.Code, rows, want)
	}
}

// Nobody has answered a field that a live change brings onto the page, so it
// takes its default there.
func TestAFieldShownLaterTakesItsDefault(t *testing.T) {
	while := func(path string) func(*ctxform.Field[leftOutModel]) (bool, error) {
		return func(ctx *ctxform.Field[leftOutModel]) (bool, error) {
			title, _ := ctx.GetRaw(path)
			return title == "", nil
		}
	}
	for name, schema := range map[string]leftOutField{
		"condition": fields.NewSelect[leftOutModel]("Status").Options(leftOutOptions).Required().DefaultValue("mon").HiddenFn(while("Title")),
		"wizard step": wizard.NewWizard[leftOutModel]("Steps").Schema(
			wizard.NewWizardStep[leftOutModel]("First").Schema(fields.NewInput[leftOutModel]("Colour")),
			wizard.NewWizardStep[leftOutModel]("Second").HiddenFn(while("../Title")).Schema(
				fields.NewSelect[leftOutModel]("Status").Options(leftOutOptions).Required().DefaultValue("mon"),
			),
		),
	} {
		t.Run(name, func(t *testing.T) {
			var rows []leftOutModel
			mux := leftOutForm(t, &rows, schema)
			page, cookies := fillForm(t, mux, "/left-out/form")
			if _, shown := browserValues(t, page)["Status"]; shown {
				t.Fatal("the field is on the page from the start")
			}
			later := changeFieldsOf(t, mux, "/left-out", "left-out", page, cookies, "Title", url.Values{"Title": {"Lamp"}})
			if got := shownValue(t, later.Body.String(), "Status"); later.Code != http.StatusOK || got != "mon" {
				t.Fatalf("status %d, the field shows %q; want 200 and its default", later.Code, got)
			}
			refused := changeFieldsOf(t, mux, "/left-out", "left-out", later.Body.String(), cookies, "", url.Values{"Status": nil})
			if refused.Code != http.StatusUnprocessableEntity || len(rows) != 0 {
				t.Fatalf("left out: status %d, saved %+v; want 422 and nothing saved", refused.Code, rows)
			}
			saved := changeFieldsOf(t, mux, "/left-out", "left-out", later.Body.String(), cookies, "", nil)
			if saved.Code != http.StatusOK || len(rows) != 1 || rows[0].Status != "mon" {
				t.Fatalf("as shown: status %d, saved %+v; want 200 and the default", saved.Code, rows)
			}
		})
	}
}
