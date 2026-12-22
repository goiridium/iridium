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
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type nativeCountryModel struct {
	ID      uint
	Name    string
	Country string
}

// nativeSelectInBrowser is a rendered native select as a browser sees it: its
// option values, the option it shows, and what the form submits for it.
type nativeSelectInBrowser struct {
	options   []string
	shown     string
	submitted []string
}

// readNativeSelect reads the select, after the user picks the option with
// value pick when picked is true.
func readNativeSelect(t *testing.T, markup string, pick string, picked bool) nativeSelectInBrowser {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(markup))
	if err != nil {
		t.Fatalf("parse select: %v", err)
	}
	var result nativeSelectInBrowser
	// Read-only, it is a text input showing the option.
	if input := doc.Find(`input[name="Country"]`); input.Length() == 1 {
		result.shown = doc.Find(`input[type="text"][readonly]`).AttrOr("value", "")
		result.submitted = []string{input.AttrOr("value", "")}
		return result
	}
	options := doc.Find(`select[name="Country"] option`)
	var chosen *goquery.Selection
	options.Each(func(_ int, option *goquery.Selection) {
		result.options = append(result.options, option.AttrOr("value", ""))
		if _, selected := option.Attr("selected"); selected {
			chosen = option
		}
	})
	if picked {
		chosen = options.FilterFunction(func(_ int, option *goquery.Selection) bool {
			return option.AttrOr("value", "") == pick
		})
		if chosen.Length() != 1 {
			t.Fatalf("no option %q to pick in %s", pick, markup)
		}
	}
	// With no option selected, a single select shows its first enabled option.
	if chosen == nil {
		chosen = options.FilterFunction(func(_ int, option *goquery.Selection) bool {
			_, disabled := option.Attr("disabled")
			return !disabled
		}).First()
	}
	if chosen.Length() == 0 {
		return result
	}
	result.shown = strings.TrimSpace(chosen.Text())
	// A disabled option is never submitted, even when selected.
	if _, disabled := chosen.Attr("disabled"); !disabled {
		result.submitted = []string{chosen.AttrOr("value", "")}
	}
	return result
}

// A native select had no empty option, so for an empty value or one no
// longer among its options the browser showed (and submitted) the first
// option while the server kept the stored value: picking that option stored
// nothing, a retired value could only be replaced by another option, and the
// select showed a country the record did not have. The markup and the
// server's idea of what the browser submits now agree, and a retired value
// has an option of its own, so the others, the empty one too, replace it.
func TestNativeSelectSubmitsWhatItShows(t *testing.T) {
	type configure func(*fields.SelectResolvable[nativeCountryModel]) *fields.SelectResolvable[nativeCountryModel]
	required := func(s *fields.SelectResolvable[nativeCountryModel]) *fields.SelectResolvable[nativeCountryModel] {
		return s.Required()
	}
	readOnly := func(s *fields.SelectResolvable[nativeCountryModel]) *fields.SelectResolvable[nativeCountryModel] {
		return s.ReadOnly()
	}
	for name, tc := range map[string]struct {
		configure configure
		stored    string
		pick      string
		picked    bool
		wantShown string
		wantCode  int
		want      string
	}{
		"empty, untouched":                       {stored: "", wantShown: "Choose a country", wantCode: http.StatusOK, want: ""},
		"empty, pick the first option":           {stored: "", pick: "ca", picked: true, wantShown: "Canada", wantCode: http.StatusOK, want: "ca"},
		"retired, untouched":                     {stored: "yu", wantShown: "No longer available", wantCode: http.StatusUnprocessableEntity, want: "yu"},
		"retired, cleared":                       {stored: "yu", pick: "", picked: true, wantShown: "Choose a country", wantCode: http.StatusOK, want: ""},
		"required, retired, untouched":           {configure: required, stored: "yu", wantShown: "No longer available", wantCode: http.StatusUnprocessableEntity, want: "yu"},
		"retired, pick the first option":         {stored: "yu", pick: "ca", picked: true, wantShown: "Canada", wantCode: http.StatusOK, want: "ca"},
		"stored, untouched":                      {stored: "fr", wantShown: "France", wantCode: http.StatusOK, want: "fr"},
		"stored, pick the first option":          {stored: "fr", pick: "ca", picked: true, wantShown: "Canada", wantCode: http.StatusOK, want: "ca"},
		"optional, cleared":                      {stored: "fr", pick: "", picked: true, wantShown: "Choose a country", wantCode: http.StatusOK, want: ""},
		"required, empty, pick the first option": {configure: required, stored: "", pick: "ca", picked: true, wantShown: "Canada", wantCode: http.StatusOK, want: "ca"},
		"required, empty, untouched":             {configure: required, stored: "", wantShown: "Choose a country", wantCode: http.StatusUnprocessableEntity, want: ""},
		"read-only, empty, untouched":            {configure: readOnly, stored: "", wantShown: "", wantCode: http.StatusOK, want: ""},
		"read-only, stored, untouched":           {configure: readOnly, stored: "fr", wantShown: "France", wantCode: http.StatusOK, want: "fr"},
		"a disabled option is not cleared": {
			configure: func(s *fields.SelectResolvable[nativeCountryModel]) *fields.SelectResolvable[nativeCountryModel] {
				return s.DisabledOptions([]string{"fr"})
			},
			stored: "fr", wantShown: "France", wantCode: http.StatusUnprocessableEntity, want: "fr",
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[nativeCountryModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []nativeCountryModel{{ID: 1, Name: "old", Country: tc.stored}}
			country := fields.NewSelect[nativeCountryModel]("Country").
				Options([]collections.Pair[string, string]{{Key: "ca", Value: "Canada"}, {Key: "fr", Value: "France"}}).
				Placeholder("Choose a country").
				Native()
			if tc.configure != nil {
				country = tc.configure(country)
			}
			definition := form.New[nativeCountryModel](slicedriver.New(&rows, nil)).
				ID("country").
				Operation("edit").
				Schema(fields.NewInput[nativeCountryModel]("Name"), country)
			resolvable := form.NewFormResolvable("country/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/country/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			var markup bytes.Buffer
			for _, field := range checkpoint.FieldsArr {
				if field.GetFormName() == "Country" {
					if err := field.Component().Render(context.Background(), &markup); err != nil {
						t.Fatal(err)
					}
				}
			}
			browser := readNativeSelect(t, markup.String(), tc.pick, tc.picked)
			if browser.shown != tc.wantShown {
				t.Fatalf("the browser shows %q, want %q (stored %q, options %q)", browser.shown, tc.wantShown, tc.stored, browser.options)
			}

			touched := []string{"Name"}
			if tc.picked {
				touched = append(touched, "Country")
			}
			request := statefulFormRequest[nativeCountryModel](t, http.MethodPost, "/country/1/form/action?feid=country", checkpoint, cookies, "",
				url.Values{"Name": {"new"}, "Country": browser.submitted}, touched, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/country/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != tc.wantCode || rows[0].Country != tc.want {
				t.Fatalf("posted %q: status %d %q, stored %q; want status %d, stored %q", browser.submitted, response.Code, firstBodyLine(response.Body.String()), rows[0].Country, tc.wantCode, tc.want)
			}
		})
	}
}

// A required select holding one of its options renders no empty option, so
// it cannot be cleared.
func TestRequiredNativeSelectHasNoEmptyOption(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	concrete := fields.NewSelectNativeConcrete("Country").
		Options([]collections.Pair[string, string]{{Key: "ca", Value: "Canada"}, {Key: "fr", Value: "France"}})
	concrete.RequiredBool = true
	concrete.DataPathStr = "Country"
	concrete.SetValue([]string{"fr"})
	var markup bytes.Buffer
	if err := concrete.Component().Render(context.Background(), &markup); err != nil {
		t.Fatal(err)
	}
	browser := readNativeSelect(t, markup.String(), "", false)
	if len(browser.options) != 2 || browser.shown != "France" {
		t.Fatalf("options %q, shown %q; want [ca fr] showing France", browser.options, browser.shown)
	}
}

// A read-only native select showed its option's key, "fr" for France, in an
// input without the field's id: its label named nothing.
func TestReadOnlyNativeSelectIsNamedByItsLabel(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	concrete := fields.NewSelectNativeConcrete("Country").
		Options([]collections.Pair[string, string]{{Key: "ca", Value: "Canada"}, {Key: "fr", Value: "France"}})
	concrete.LabelStr = "Country"
	concrete.ReadOnlyBool = true
	concrete.DataPathStr = "Country"
	concrete.SetValue([]string{"fr"})
	var markup bytes.Buffer
	if err := concrete.Component().Render(context.Background(), &markup); err != nil {
		t.Fatal(err)
	}
	doc, err := goquery.NewDocumentFromReader(&markup)
	if err != nil {
		t.Fatal(err)
	}
	shown := doc.Find("#" + doc.Find("label").AttrOr("for", "missing"))
	if shown.Length() != 1 || shown.AttrOr("value", "") != "France" {
		html, _ := doc.Find("body").Html()
		t.Fatalf("the label names %d inputs, want the one showing France: %s", shown.Length(), html)
	}
}
