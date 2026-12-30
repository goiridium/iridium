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

	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/notification"
)

// A repeater change the form doesn't allow (a capability that is off, a count
// limit) was answered like a broken form: "This form can no longer be
// continued. Reload it to continue." The page drops the change and goes on, so
// a save says that it could not be applied, and any other request leaves it
// out and says why. Only a malformed command still gets the reload message.
func TestRefusedRepeaterChangesSaySo(t *testing.T) {
	const refused = "That change could not be applied."
	const invalid = "This form can no longer be continued."
	lines := make([]repCountLine, 120)
	for i := range lines {
		lines[i] = repCountLine{Text: fmt.Sprintf("line %d", i)}
	}
	h := newRepCountHarness(t, repCountModel{ID: 1, Title: "t", Lines: lines, Notes: []repCountNote{{}}})
	checkpoint, cookies, cards := h.render(t)
	for name, tc := range map[string]struct {
		command formstate.StructuralCommand
		leftOut bool
		reason  string
	}{
		"remove a row that is no longer there": {formstate.StructuralCommand{Type: "remove", Path: "Lines", ItemID: "0123456789abcdef0123456789abcdef"}, true, ""},
		"remove from a repeater without it":    {formstate.StructuralCommand{Type: "remove", Path: "Notes", ItemID: cards["Notes"][0]}, true, refused},
		"add past the cap":                     {formstate.StructuralCommand{Type: "add", Path: "Lines"}, true, "Maximum number of items: 100"},
		"a remove without a row":               {formstate.StructuralCommand{Type: "remove", Path: "Lines"}, false, invalid},
		"a path that is not a repeater":        {formstate.StructuralCommand{Type: "add", Path: "Title"}, false, invalid},
	} {
		t.Run(name, func(t *testing.T) {
			meta, err := json.Marshal(formstate.SubmissionMeta{
				Version:  formstate.SubmissionMetaProtocolVersion,
				Commands: []formstate.StructuralCommand{tc.command},
			})
			if err != nil {
				t.Fatal(err)
			}
			send := func(route string) (int, string) {
				values := lineValues("Lines", lines)
				values.Set("Title", "t")
				values.Set("Notes[0].Note", "")
				request := statefulFormRequest[repCountModel](t, http.MethodPost, route+"?feid=rc", checkpoint, cookies, "",
					values, nil, url.Values{form.MetaFieldName: {string(meta)}})
				request.Header.Set("HX-Request", "true")
				response := httptest.NewRecorder()
				notification.InResponse(h.mux).ServeHTTP(response, request)
				return response.Code, response.Body.String()
			}

			want := invalid
			if tc.leftOut {
				want = refused
			}
			if code, body := send("/rc/1/form/action"); code != http.StatusBadRequest || !strings.Contains(body, want) {
				t.Errorf("a save: status %d, body %q; want 400 %q", code, firstBodyLine(body), want)
			}
			code, body := send("/rc/1/form")
			if !tc.leftOut {
				if code != http.StatusBadRequest || !strings.Contains(body, invalid) {
					t.Errorf("a refresh: status %d, body %q; want 400 %q", code, firstBodyLine(body), invalid)
				}
				return
			}
			toasts := strings.Join(toastsIn(t, body), "")
			if code != http.StatusOK || (toasts == "") != (tc.reason == "") || !strings.Contains(toasts, tc.reason) {
				t.Errorf("a refresh: status %d, body %q, told %q; want the form, told %q", code, firstBodyLine(body), toasts, tc.reason)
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
