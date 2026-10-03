package form_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// The custom select dropped a stored value no longer among its options when
// it rendered, so saving the form cleared it without a word, while the
// native select keeps such a value and refuses it until the user changes it.
// The custom select now does the same.
func TestCustomSelectKeepsAndRefusesARetiredValue(t *testing.T) {
	for name, tc := range map[string]struct {
		stored   string
		pick     string
		wantCode int
		want     string
	}{
		"retired, untouched":     {stored: "yu", wantCode: http.StatusUnprocessableEntity, want: "yu"},
		"retired, another value": {stored: "yu", pick: "ca", wantCode: http.StatusOK, want: "ca"},
		"stored, untouched":      {stored: "fr", wantCode: http.StatusOK, want: "fr"},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[nativeCountryModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []nativeCountryModel{{ID: 1, Name: "old", Country: tc.stored}}
			country := components.NewSelectResolvable[nativeCountryModel, string]("Country").
				Options([]collections.Pair[string, string]{{Key: "ca", Value: "Canada"}, {Key: "fr", Value: "France"}})
			definition := form.NewForm[nativeCountryModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("country").
				Operation("edit").
				Schema(components.NewInputResolvable[nativeCountryModel, string]("Name"), country)
			resolvable := form.NewFormResolvable("country/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/country/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			// What the rendered select submits: its hidden inputs.
			var markup bytes.Buffer
			for _, field := range checkpoint.FieldsArr {
				if field.GetFormName() == "Country" {
					if err := field.Component().Render(context.Background(), &markup); err != nil {
						t.Fatal(err)
					}
				}
			}
			doc, err := goquery.NewDocumentFromReader(strings.NewReader(markup.String()))
			if err != nil {
				t.Fatal(err)
			}
			var submitted []string
			doc.Find(`input[name="Country"]`).Each(func(_ int, input *goquery.Selection) {
				submitted = append(submitted, input.AttrOr("value", ""))
			})
			touched := []string{"Name"}
			if tc.pick != "" {
				submitted = []string{tc.pick}
				touched = append(touched, "Country")
			} else if tc.stored == "yu" && (len(submitted) != 1 || submitted[0] != "yu") {
				t.Fatalf("the select shows and submits %q, want the stored yu", submitted)
			}

			request := statefulFormRequest[nativeCountryModel](t, http.MethodPost, "/country/1/form/action?feid=country", checkpoint, cookies, "",
				url.Values{"Name": {"new"}, "Country": submitted}, touched, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/country/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != tc.wantCode || rows[0].Country != tc.want {
				t.Fatalf("posted %q: status %d %q, stored %q; want status %d, stored %q", submitted, response.Code, firstBodyLine(response.Body.String()), rows[0].Country, tc.wantCode, tc.want)
			}
		})
	}
}
