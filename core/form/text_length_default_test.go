package form_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// A text input had a maximum length of 100 unless it set its own: a longer
// value (an address, a title) was refused by the server and cut short by the
// browser's maxlength. A text input has no limit now unless it sets one, and
// the limits it sets still hold, in the page and on the server.
func TestTextInputsHaveNoDefaultMaximumLength(t *testing.T) {
	long := strings.Repeat("a", 150)
	for name, tc := range map[string]struct {
		input     *components.InputResolvable[lengthLimitedModel, string]
		value     string
		accepted  bool
		maxlength string
	}{
		"no limit, 150 characters":     {input: components.NewInputResolvable[lengthLimitedModel, string]("Code"), value: long, accepted: true},
		"MaxLength(5), 6 characters":   {input: components.NewInputResolvable[lengthLimitedModel, string]("Code").MaxLength(5), value: "abcdef", maxlength: `maxlength="5"`},
		"MinLength(3), 2 characters":   {input: components.NewInputResolvable[lengthLimitedModel, string]("Code").MinLength(3), value: "ab"},
		"MinLength(3), 150 characters": {input: components.NewInputResolvable[lengthLimitedModel, string]("Code").MinLength(3), value: long, accepted: true},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[lengthLimitedModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []lengthLimitedModel{{ID: 1, Code: "A1"}}
			definition := form.NewForm[lengthLimitedModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("limited").Operation("edit").Schema(tc.input)
			resolvable := form.NewFormResolvable("limited/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/limited/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			var rendered strings.Builder
			if err := checkpoint.FieldsArr[0].Component().Render(context.Background(), &rendered); err != nil {
				t.Fatal(err)
			}
			if got := rendered.String(); tc.maxlength == "" && strings.Contains(got, "maxlength=") || tc.maxlength != "" && !strings.Contains(got, tc.maxlength) {
				t.Errorf("the input renders %q; want maxlength %q", attributeOf(got, "maxlength="), tc.maxlength)
			}

			request := statefulFormRequest[lengthLimitedModel](t, http.MethodPost, "/limited/1/form/action?feid=limited", checkpoint, cookies, "",
				url.Values{"Code": {tc.value}}, []string{"Code"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/limited/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			want := http.StatusUnprocessableEntity
			if tc.accepted {
				want = http.StatusOK
			}
			if response.Code != want {
				t.Fatalf("saving %d characters: status %d, want %d", len(tc.value), response.Code, want)
			}
		})
	}
}

// attributeOf returns the text around the first occurrence of name in html.
func attributeOf(html, name string) string {
	index := strings.Index(html, name)
	if index < 0 {
		return ""
	}
	end := min(index+len(name)+8, len(html))
	return html[index:end]
}
