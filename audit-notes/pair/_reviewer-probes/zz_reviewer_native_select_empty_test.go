package form_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type rvCountryModel struct {
	ID      uint
	Name    string
	Country string
}

// Reviewer probe: the user picks an option in a native select whose record
// value is empty or retired. The browser shows the first option as selected
// already, so picking it posts the same value it would post untouched.
func TestReviewerNativeSelectPickingAnOption(t *testing.T) {
	for name, tc := range map[string]struct{ stored, posted string }{
		"empty, pick the first option":          {"", "ca"},
		"empty, pick another option":            {"", "fr"},
		"retired, pick the first option":        {"yu", "ca"},
		"retired, pick another option":          {"yu", "fr"},
		"stored second, pick the first option":  {"fr", "ca"},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[rvCountryModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []rvCountryModel{{ID: 1, Name: "old", Country: tc.stored}}
			definition := form.NewForm[rvCountryModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("country").
				Operation("edit").
				Schema(
					components.NewInputResolvable[rvCountryModel, string]("Name"),
					components.NewSelectResolvable[rvCountryModel, string]("Country").
						Options([]collections.Pair[string, string]{{Key: "ca", Value: "Canada"}, {Key: "fr", Value: "France"}}).
						Native(),
				)
			resolvable := form.NewFormResolvable("country/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/country/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			request := statefulFormRequest[rvCountryModel](t, http.MethodPost, "/country/1/form/action?feid=country", checkpoint, cookies, "",
				url.Values{"Name": {"new"}, "Country": {tc.posted}}, []string{"Name", "Country"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/country/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			t.Logf("status %d rows %+v", response.Code, rows)
			if rows[0].Country != tc.posted {
				t.Fatalf("picked %q, stored %q (status %d)", tc.posted, rows[0].Country, response.Code)
			}
		})
	}
}

// Reviewer probe: an optional native select whose record value is empty (or
// no longer an option) renders no selected option and no empty option, so a
// browser submits the first option (HTML's selectedness algorithm).
func TestReviewerNativeSelectWithoutAValue(t *testing.T) {
	for name, stored := range map[string]string{"empty": "", "retired option": "yu"} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[rvCountryModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []rvCountryModel{{ID: 1, Name: "old", Country: stored}}
			definition := form.NewForm[rvCountryModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("country").
				Operation("edit").
				Schema(
					components.NewInputResolvable[rvCountryModel, string]("Name"),
					components.NewSelectResolvable[rvCountryModel, string]("Country").
						Options([]collections.Pair[string, string]{{Key: "ca", Value: "Canada"}, {Key: "fr", Value: "France"}}).
						Native(),
				)
			resolvable := form.NewFormResolvable("country/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/country/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			for _, f := range checkpoint.FieldsArr {
				if f.GetFormName() != "Country" {
					continue
				}
				var html bytes.Buffer
				if err := f.Component().Render(context.Background(), &html); err != nil {
					t.Fatal(err)
				}
				start := strings.Index(html.String(), "<select")
				t.Logf("rendered: %s", html.String()[start:])
			}
			// What a browser posts after the user edits only Name.
			request := statefulFormRequest[rvCountryModel](t, http.MethodPost, "/country/1/form/action?feid=country", checkpoint, cookies, "",
				url.Values{"Name": {"new"}, "Country": {"ca"}}, []string{"Name"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/country/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			t.Logf("status %d rows %+v", response.Code, rows)
			if rows[0].Country != stored {
				t.Fatalf("editing only Name changed Country from %q to %q", stored, rows[0].Country)
			}
		})
	}
}
