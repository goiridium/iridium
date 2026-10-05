package formworkflows_test

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/field/layout/tabs"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// Tab layouts give a repeater a tree address different from its collection
// path. A rendered trigger must add a row, while invented triggers are refused.
func TestTabRepeaterTriggerAddsAndSavesOnlyItsOwnCollection(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[pathModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []pathModel{{ID: 1, Archive: pathArchive{Items: []pathLine{{Note: "keep"}}}}}
	def := form.NewForm[pathModel](slicedriver.NewSliceDriver(&rows, nil)).FEID("tabbed").Operation("edit").Schema(
		tabs.NewTabContainerResolvable[pathModel]("Options").Schema(
			tabs.NewTabResolvable[pathModel]("Current").Schema(
				repeater.NewRepeaterResolvable[pathModel]("Items").Schema(components.NewInputResolvable[pathModel, string]("Note")),
			),
		),
	)
	resolved := form.NewFormResolvable("tabbed/{id}", def)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolved, wrapper.NewGeneralMux(mux))
	req := httptest.NewRequest("GET", "/tabbed/1/form", nil)
	req.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolved, req)
	trigger := ""
	for _, f := range flattenedFields(checkpoint.FieldsArr) {
		if r, ok := f.(*repeater.RepeaterConcrete); ok {
			trigger = r.GetFormIdentifier()
		}
	}
	if trigger == "" || trigger == "Items" {
		t.Fatalf("expected a tab tree address, got %q", trigger)
	}
	meta, _ := json.Marshal(formstate.SubmissionMeta{Version: 1, Touched: []string{trigger}, Commands: []formstate.StructuralCommand{{Type: "add", Path: "Items"}}})
	post := func(header string) *httptest.ResponseRecorder {
		v := url.Values{form.StateFieldName: {checkpoint.StateTokenStr}, form.MetaFieldName: {string(meta)}}
		r := httptest.NewRequest("POST", "/tabbed/1/form/live?feid=tabbed", strings.NewReader(v.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("HX-Request", "true")
		r.Header.Set("X-Iridium-Field", header)
		for _, c := range cookies {
			r.AddCookie(c)
		}
		out := httptest.NewRecorder()
		mux.ServeHTTP(out, r)
		return out
	}
	if out := post("Invented.Items"); out.Code != 400 {
		t.Fatalf("forged trigger: %d", out.Code)
	}
	out := post(trigger)
	if out.Code != 200 {
		t.Fatalf("rendered repeater trigger: %d %s", out.Code, "form continuation refused")
	}
	token := renderedStateToken.FindStringSubmatch(out.Body.String())
	if token == nil {
		t.Fatal("added row did not issue a new checkpoint")
	}
	checkpoint.StateTokenStr = html.UnescapeString(token[1] + token[2])
	save := statefulFormRequest[pathModel](t, "POST", "/tabbed/1/form/action?feid=tabbed", checkpoint, cookies, "", url.Values{"Items[0].Note": {"new row"}}, []string{"Items[0].Note"}, nil)
	save.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, save)
	if rec.Code != 200 || len(rows[0].Items) != 1 || rows[0].Items[0].Note != "new row" || rows[0].Archive.Items[0].Note != "keep" {
		t.Fatalf("save: status %d, record %+v", rec.Code, rows[0])
	}
}
