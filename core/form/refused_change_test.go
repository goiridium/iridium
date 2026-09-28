package form_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
)

// A repeater change the form refuses (a row that is no longer there, a
// capability that is off, a count limit) is dropped by the page, which keeps
// working, but the server answered it like a broken form: "This form can no
// longer be continued. Reload it to continue." It now says the change could
// not be applied; only a malformed command still gets the reload message.
func TestRefusedRepeaterChangesSaySo(t *testing.T) {
	const refused = "That change could not be applied."
	const invalid = "This form can no longer be continued."
	lines := make([]repCountLine, 120)
	for i := range lines {
		lines[i] = repCountLine{Text: fmt.Sprintf("line %d", i)}
	}
	for name, tc := range map[string]struct {
		command formstate.StructuralCommand
		want    string
	}{
		"remove a row that is no longer there": {formstate.StructuralCommand{Type: "remove", Path: "Lines", ItemID: "0123456789abcdef0123456789abcdef"}, refused},
		"remove from a repeater without it":    {formstate.StructuralCommand{Type: "remove", Path: "Notes", ItemID: "0123456789abcdef0123456789abcdef"}, refused},
		"add past the cap":                     {formstate.StructuralCommand{Type: "add", Path: "Lines"}, refused},
		"a remove without a row":               {formstate.StructuralCommand{Type: "remove", Path: "Lines"}, invalid},
		"a path that is not a repeater":        {formstate.StructuralCommand{Type: "add", Path: "Title"}, invalid},
	} {
		t.Run(name, func(t *testing.T) {
			h := newRepCountHarness(t, repCountModel{ID: 1, Title: "t", Lines: lines, Notes: []repCountNote{{}}})
			checkpoint, cookies, _ := h.render(t)
			meta, err := json.Marshal(formstate.SubmissionMeta{
				Version:  formstate.SubmissionMetaProtocolVersion,
				Commands: []formstate.StructuralCommand{tc.command},
			})
			if err != nil {
				t.Fatal(err)
			}
			values := lineValues("Lines", lines)
			values.Set("Title", "t")
			values.Set("Notes[0].Note", "")
			request := statefulFormRequest[repCountModel](t, http.MethodPost, "/rc/1/form?feid=rc", checkpoint, cookies, "",
				values, nil, url.Values{form.MetaFieldName: {string(meta)}})
			request.Header.Set("HX-Request", "true")
			response := httptest.NewRecorder()
			h.mux.ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), tc.want) {
				t.Fatalf("status %d, body %q; want 400 %q", response.Code, firstBodyLine(response.Body.String()), tc.want)
			}
		})
	}
}

// Form state failures reached the browser in English whatever the locale:
// the error writer sent the failure's own text instead of its translation.
func TestFormStateFailuresAreTranslated(t *testing.T) {
	h := newRepCountHarness(t, repCountModel{ID: 1, Title: "t"})
	checkpoint, cookies, _ := h.render(t)
	checkpoint.StateTokenStr = "not-a-checkpoint"
	request := statefulFormRequest[repCountModel](t, http.MethodPost, "/rc/1/form/action?feid=rc", checkpoint, cookies, "",
		url.Values{"Title": {"changed"}}, []string{"Title"}, nil)
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.Locale, "fr"))
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	h.mux.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "Ce formulaire ne peut plus être poursuivi") {
		t.Fatalf("status %d, body %q; want the French message", response.Code, firstBodyLine(response.Body.String()))
	}
}
