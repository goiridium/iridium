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
	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// A stored value that is now a disabled option of a custom select stays
// selected, and the form refuses to save until the user picks another value,
// as with a value that is no longer an option at all.
func TestCustomSelectRefusesAStoredValueThatIsNowDisabled(t *testing.T) {
	for name, tc := range map[string]struct {
		pick     string
		wantCode int
		want     string
	}{
		"untouched":      {wantCode: http.StatusUnprocessableEntity, want: "fr"},
		"another option": {pick: "ca", wantCode: http.StatusOK, want: "ca"},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[nativeCountryModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []nativeCountryModel{{ID: 1, Name: "old", Country: "fr"}}
			country := components.NewSelectResolvable[nativeCountryModel, string]("Country").
				Options([]collections.Pair[string, string]{{Key: "ca", Value: "Canada"}, {Key: "fr", Value: "France"}}).
				DisabledOptions([]string{"fr"})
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
			} else if len(submitted) != 1 || submitted[0] != "fr" {
				t.Fatalf("the select submits %q, want the stored fr", submitted)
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
