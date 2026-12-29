package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// A number input holding an int model field (Number() on Count) kept the
// default 0.01 step, so the browser let the user enter 1.5, the server's step
// rules accepted it, and storing it then failed with the generic "Please
// enter a valid value". The input now steps by 1 and refuses a fraction as an
// integer.
func TestNumberInputOnAnIntegerFieldTakesWholeNumbers(t *testing.T) {
	for _, tc := range []struct {
		value    string
		accepted bool
	}{{"1.5", false}, {"7", true}} {
		t.Run(tc.value, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[steppedModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []steppedModel{{ID: 1, Count: 5}}
			definition := form.New[steppedModel](slicedriver.New(&rows, nil)).
				ID("whole").
				Operation("edit").
				Schema(fields.NewInput[steppedModel]("Count").Number())
			resolvable := form.NewFormResolvable("whole/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/whole/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			for _, f := range checkpoint.FieldsArr {
				if input, ok := f.(*fields.InputConcrete); ok && input.NumericStepFlt != 1 {
					t.Fatalf("the Count input renders step %v, want 1", input.NumericStepFlt)
				}
			}

			request := statefulFormRequest[steppedModel](t, http.MethodPost, "/whole/1/form/action?feid=whole", checkpoint, cookies, "",
				url.Values{"Count": {tc.value}}, []string{"Count"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/whole/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if tc.accepted {
				if response.Code != http.StatusOK || rows[0].Count != 7 {
					t.Fatalf("Count=7: status %d, rows %+v", response.Code, rows)
				}
				return
			}
			if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), "Must be an integer") {
				t.Fatalf("Count=1.5: status %d, want 422 with the integer message; body %q", response.Code, firstBodyLine(response.Body.String()))
			}
			if rows[0].Count != 5 {
				t.Fatalf("Count=1.5 changed the record: %+v", rows)
			}
		})
	}
}

var countMessages = regexp.MustCompile(`(?s)<(?:p|ul) id="Count-error"[^>]*>(.*?)</(?:p|ul)>`)

// messagesUnderCount returns what the page says under the Count field.
func messagesUnderCount(body string) []string {
	shown := countMessages.FindStringSubmatch(body)
	if shown == nil {
		return nil
	}
	var messages []string
	for _, item := range strings.Split(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(shown[1], "\n"), "\n") {
		if item = strings.TrimSpace(item); item != "" {
			messages = append(messages, item)
		}
	}
	return messages
}

// An integer field given 2.5 showed three messages for one mistake: "Must be
// an integer", "Must be in steps of 1 from 1" and "Invalid decimal format (max
// 0 places)". It also refused 1e3, which a browser's number box takes as 1000.
func TestAnIntegerFieldReadsWholeNumbersAndSaysOnceWhatIsNot(t *testing.T) {
	notWhole := []string{"Must be an integer"}
	tooLow := []string{"Must be between 1 and 2000"}
	for typed, want := range map[string]struct {
		saved    int
		messages []string
	}{
		"7":                  {saved: 7},
		"1e3":                {saved: 1000},
		"1.5E1":              {saved: 15},
		"12.0":               {saved: 12},
		"20e-1":              {saved: 2},
		"2.5":                {messages: notWhole},
		"25e-1":              {messages: notWhole},
		"0.5":                {messages: notWhole},
		"9007199254740992.5": {messages: notWhole},
		"1e400":              {messages: notWhole},
		"1e-999999999":       {messages: notWhole},
		"x":                  {messages: notWhole},
		"0":                  {messages: tooLow},
		"-1e2":               {messages: tooLow},
	} {
		t.Run(typed, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[steppedModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []steppedModel{{ID: 1, Count: 5}}
			var updated []int
			definition := form.New[steppedModel](slicedriver.New(&rows, nil)).ID("whole").Operation("edit").
				Schema(fields.NewInput[steppedModel]("Count").Integer().MinValue(1).MaxValue(2000).Live().
					AfterStateUpdatedAs(func(count int, _ *ctxform.Field[steppedModel]) (int, error) {
						updated = append(updated, count)
						return count, nil
					}))
			mux := http.NewServeMux()
			form.RegisterRoutes(form.NewFormResolvable("whole/{id}", definition), wrapper.NewGeneralMux(mux))
			page, cookies := fillForm(t, mux, "/whole/1/form")

			live := browserSubmit(t, mux, "/whole/1/form/live?feid=whole", "/whole/1/edit", page, cookies, url.Values{"Count": {typed}})
			if got := messagesUnderCount(live.Body.String()); !slices.Equal(got, want.messages) {
				t.Errorf("typed: status %d, messages %q, want %q", live.Code, got, want.messages)
			}
			if want.messages == nil && !slices.Equal(updated, []int{want.saved}) {
				t.Errorf("AfterStateUpdated was given %v, want %d", updated, want.saved)
			}

			saved := browserSubmit(t, mux, "/whole/1/form/action?feid=whole", "/whole/1/edit", page, cookies, url.Values{"Count": {typed}})
			if want.messages != nil {
				if got := messagesUnderCount(saved.Body.String()); saved.Code != http.StatusUnprocessableEntity || !slices.Equal(got, want.messages) || rows[0].Count != 5 {
					t.Errorf("saved: status %d, messages %q, count %d; want %q and the count kept", saved.Code, got, rows[0].Count, want.messages)
				}
				return
			}
			if saved.Code != http.StatusOK || rows[0].Count != want.saved {
				t.Errorf("saved: status %d, count %d, want %d", saved.Code, rows[0].Count, want.saved)
			}
		})
	}
}
