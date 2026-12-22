package form_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type goneOptionModel struct {
	ID    uint
	Team  string
	Teams []string
}

// saveTeams opens the form of a record holding stored, saves it with
// submitted, and returns the answer's status and the errors it shows.
func saveTeams(t *testing.T, locale string, team field.IFormFieldResolvable[goneOptionModel], stored goneOptionModel, submitted url.Values) (int, []string) {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[goneOptionModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []goneOptionModel{stored}
	resolvable := form.NewFormResolvable("team/{id}", form.New[goneOptionModel](slicedriver.New(&rows, nil)).ID("team").Operation("edit").Schema(team))
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	inLocale := func(r *http.Request) *http.Request {
		return r.WithContext(context.WithValue(r.Context(), ctxkeys.Locale, locale))
	}
	open := httptest.NewRequest(http.MethodGet, "/team/1/form", nil)
	open.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, inLocale(open))

	var touched []string
	for name := range submitted {
		touched = append(touched, name)
	}
	save := statefulFormRequest[goneOptionModel](t, http.MethodPost, "/team/1/form/action?feid=team", checkpoint, cookies, "", submitted, touched, nil)
	save.Header.Set("HX-Request", "true")
	save.Header.Set("HX-Current-URL", "/team/1/edit")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, inLocale(save))
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(response.Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	var errors []string
	doc.Find(".ir-validation-message-primary").Each(func(_ int, message *goquery.Selection) {
		errors = append(errors, strings.TrimSpace(message.Text()))
	})
	return response.Code, errors
}

// The options rule of a select or radio named the options by their keys, "All
// values must be one of: 1, 2", for a group deleted since the record was
// saved as for a value that never was an option. It names them by the labels
// people choose from, and says when the stored option is the one that's gone.
// A value that isn't an option is never repeated.
func TestTheOptionsRuleSpeaksOfLabels(t *testing.T) {
	options := []collections.Pair[string, string]{{Key: "1", Value: "Founders"}, {Key: "2", Value: "Research"}, {Key: "3", Value: "Sales"}}
	sel := func(name string) *fields.SelectResolvable[goneOptionModel] {
		return fields.NewSelect[goneOptionModel](name).Options(options)
	}
	const gone = "This option is no longer available. Choose another."
	for name, c := range map[string]struct {
		field     field.IFormFieldResolvable[goneOptionModel]
		stored    goneOptionModel
		submitted url.Values
		locale    string
		want      string
	}{
		"select, stored option gone":        {field: sel("Team"), stored: goneOptionModel{Team: "9"}, want: gone},
		"native select, stored option gone": {field: sel("Team").Native(), stored: goneOptionModel{Team: "9"}, want: gone},
		"radio, stored option gone":         {field: fields.NewRadio[goneOptionModel]("Team").Options(options), stored: goneOptionModel{Team: "9"}, want: gone},
		"several, a stored option gone":     {field: sel("Teams").Multiple(), stored: goneOptionModel{Teams: []string{"1", "9"}}, want: gone},
		"in French":                         {field: sel("Team"), stored: goneOptionModel{Team: "9"}, locale: "fr", want: "Cette option n’est plus disponible. Choisissez-en une autre."},
		"no options left":                   {field: fields.NewSelect[goneOptionModel]("Team"), stored: goneOptionModel{Team: "1"}, want: gone},

		"select, never an option": {field: sel("Team"), stored: goneOptionModel{Team: "1"}, submitted: url.Values{"Team": {"77"}}, want: "Must be one of: Founders, Research, Sales"},
		"radio, never an option": {field: fields.NewRadio[goneOptionModel]("Team").Options(options), stored: goneOptionModel{Team: "1"}, submitted: url.Values{"Team": {"77"}},
			want: "Must be one of: Founders, Research, Sales"},
		"several, one never an option": {field: sel("Teams").Multiple(), stored: goneOptionModel{Teams: []string{"1"}}, submitted: url.Values{"Teams": {"1", "77"}},
			want: "All values must be one of: Founders, Research, Sales"},
		"none to choose": {field: sel("Team").DisabledOptions([]string{"1", "2", "3"}), stored: goneOptionModel{}, submitted: url.Values{"Team": {"77"}}, want: gone},

		"disabled option":               {field: sel("Team").DisabledOptions([]string{"3"}), stored: goneOptionModel{Team: "3"}, want: "Can't be Sales"},
		"a disabled option isn't named": {field: sel("Team").DisabledOptions([]string{"3"}), stored: goneOptionModel{Team: "1"}, submitted: url.Values{"Team": {"77"}}, want: "Must be one of: Founders, Research"},

		"the field's own list message": {field: sel("Team").ValidationMessages(map[string]string{"validation.in": "Pick a team"}), stored: goneOptionModel{Team: "9"}, want: "Pick a team"},
		"the field's own two messages": {field: sel("Team").ValidationMessages(map[string]string{"validation.in": "Pick a team", "validation.option_unavailable": "That team is gone"}),
			stored: goneOptionModel{Team: "9"}, want: "That team is gone"},
	} {
		t.Run(name, func(t *testing.T) {
			c.stored.ID = 1
			locale := c.locale
			if locale == "" {
				locale = "en"
			}
			code, errors := saveTeams(t, locale, c.field, c.stored, c.submitted)
			if code != http.StatusUnprocessableEntity || !slices.Equal(errors, []string{c.want}) {
				t.Errorf("status %d, errors %q; want the save refused with %q", code, errors, c.want)
			}
		})
	}
}

// A select showed a stored value that is no longer an option by its key. A
// remote select's options are only its first results, so it says so when
// OptionLabelFromValue doesn't find the key, and shows the key without one.
func TestASelectSaysItsStoredOptionIsGone(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[goneOptionModel]()
	viewdefaults.RegisterDefaultViews()
	options := []collections.Pair[string, string]{{Key: "1", Value: "Founders"}}
	search := func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error) { return options, nil }
	for name, c := range map[string]struct {
		field  *fields.SelectResolvable[goneOptionModel]
		stored goneOptionModel
		labels []string
	}{
		"select":        {fields.NewSelect[goneOptionModel]("Team").Options(options), goneOptionModel{Team: "9"}, []string{"No longer available"}},
		"several":       {fields.NewSelect[goneOptionModel]("Teams").Multiple().Options(options), goneOptionModel{Teams: []string{"1", "9"}}, []string{"Founders", "No longer available"}},
		"still offered": {fields.NewSelect[goneOptionModel]("Team").Options(options), goneOptionModel{Team: "1"}, []string{"Founders"}},
		"remote, not found": {fields.NewSelect[goneOptionModel]("Team").SearchResultsUsing(search).
			OptionLabelFromValue(func(*ctxform.Field[goneOptionModel], string) (string, error) { return "", http.ErrMissingFile }), goneOptionModel{Team: "9"}, []string{"No longer available"}},
		"remote, unknown": {fields.NewSelect[goneOptionModel]("Team").SearchResultsUsing(search), goneOptionModel{Team: "9"}, []string{"9"}},
	} {
		t.Run(name, func(t *testing.T) {
			c.stored.ID = 1
			rows := []goneOptionModel{c.stored}
			resolvable := form.NewFormResolvable("team/{id}", form.New[goneOptionModel](slicedriver.New(&rows, nil)).ID("team").Operation("edit").Schema(c.field))
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(http.NewServeMux()))
			open := httptest.NewRequest(http.MethodGet, "/team/1/form", nil)
			open.SetPathValue("id", "1")
			checkpoint, _ := renderStatefulFormRequest(t, resolvable, open)
			for _, concrete := range checkpoint.FieldsArr {
				if sel, ok := concrete.(*fields.SelectConcrete); ok && !slices.Equal(sel.AlpineLabelsArr, c.labels) {
					t.Errorf("the select shows %q, want %q", sel.AlpineLabelsArr, c.labels)
				}
			}
		})
	}
}
