package form_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/network/wrapper"
)

type lockingModel struct {
	ID    uint
	Phase string
	Title string
}

type lockingInput = fields.InputResolvable[lockingModel]

// lockingForm serves the edit form of a record titled "stored". Phase is live
// and Title is locked by lock.
func lockingForm(t *testing.T, lock func(*lockingInput) *lockingInput) (http.Handler, *lockingModel) {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[lockingModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []lockingModel{{ID: 1, Phase: "open", Title: "stored"}}
	resolvable := form.NewFormResolvable("locking/{id}", form.New[lockingModel](slicedriver.New(&rows, nil)).ID("locking").Operation("edit").
		Schema(fields.NewInput[lockingModel]("Phase").Live(), lock(fields.NewInput[lockingModel]("Title"))).RerenderAfterSubmit())
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	return mux, &rows[0]
}

// changeFields posts the locking form in body with changes.
func changeFields(t *testing.T, mux http.Handler, body string, cookies []*http.Cookie, trigger string, changes url.Values) *httptest.ResponseRecorder {
	t.Helper()
	return changeFieldsOf(t, mux, "/locking/1", "locking", body, cookies, trigger, changes)
}

// changeFieldsOf posts the form in body, which has the ID id and is served at
// path, with changes: as a browser does when the live field trigger changed,
// or to save when trigger is empty.
func changeFieldsOf(t *testing.T, mux http.Handler, path, id, body string, cookies []*http.Cookie, trigger string, changes url.Values) *httptest.ResponseRecorder {
	t.Helper()
	values := browserValues(t, body)
	touched := make([]string, 0, len(changes))
	for name, items := range changes {
		values[name] = items
		touched = append(touched, name)
	}
	meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Touched: touched})
	if err != nil {
		t.Fatal(err)
	}
	values.Set(form.MetaFieldName, string(meta))
	route := "live"
	if trigger == "" {
		route = "action"
	}
	return postForm(mux, path+"/form/"+route+"?feid="+id, path+"/edit", values, cookies, trigger)
}

// Someone types a title, then picks the phase that locks it. The live request
// carries both, and was refused because the title is locked now: "This form
// can no longer be continued." So was every request after it, a save and one
// that picks the first phase again included, until the page was reloaded
// without what they had typed.
func TestALiveChangeThatLocksAnEditedFieldIsAccepted(t *testing.T) {
	closed := func(ctx *ctxform.Field[lockingModel]) (bool, error) {
		phase, err := ctx.Raw().Get(ref.Path[string]("Phase"))
		return phase == "closed", err
	}
	for name, lock := range map[string]func(*lockingInput) *lockingInput{
		"read-only": func(f *lockingInput) *lockingInput { return f.ReadOnlyFn(closed) },
		"disabled":  func(f *lockingInput) *lockingInput { return f.DisabledFn(closed) },
	} {
		t.Run(name, func(t *testing.T) {
			mux, record := lockingForm(t, lock)
			page, cookies := fillForm(t, mux, "/locking/1/form")

			locked := changeFields(t, mux, page, cookies, "Phase", url.Values{"Title": {"typed"}, "Phase": {"closed"}})
			if locked.Code != http.StatusOK || !strings.Contains(locked.Body.String(), `value="typed"`) {
				t.Fatalf("the change that locks the title: status %d, body %q; want 200 and the typed title", locked.Code, firstBodyLine(locked.Body.String()))
			}

			open := changeFields(t, mux, locked.Body.String(), cookies, "Phase", url.Values{"Phase": {"open"}})
			if open.Code != http.StatusOK || browserValues(t, open.Body.String()).Get("Title") != "typed" {
				t.Fatalf("the change that frees it again: status %d, body %q; want 200 and the typed title", open.Code, firstBodyLine(open.Body.String()))
			}

			if saved := changeFields(t, mux, locked.Body.String(), cookies, "", nil); saved.Code != http.StatusOK {
				t.Fatalf("the save: status %d, body %q", saved.Code, firstBodyLine(saved.Body.String()))
			}
			if want := (lockingModel{ID: 1, Phase: "closed", Title: "stored"}); *record != want {
				t.Fatalf("saved %+v, want %+v: a locked field keeps its stored value", *record, want)
			}
		})
	}
}

// A field locked by something outside the form, such as a permission that was
// taken away while the form was open, refuses a change wherever it comes from.
func TestAFieldLockedFromOutsideTheFormRefusesAChange(t *testing.T) {
	for _, trigger := range []string{"Phase", ""} {
		allowed := true
		mux, record := lockingForm(t, func(f *lockingInput) *lockingInput {
			return f.ReadOnlyFn(func(*ctxform.Field[lockingModel]) (bool, error) { return !allowed, nil })
		})
		page, cookies := fillForm(t, mux, "/locking/1/form")
		allowed = false
		response := changeFields(t, mux, page, cookies, trigger, url.Values{"Title": {"typed"}, "Phase": {"closed"}})
		if want := (lockingModel{ID: 1, Phase: "open", Title: "stored"}); response.Code != http.StatusBadRequest || *record != want {
			t.Errorf("trigger %q: status %d, record %+v; want 400 and %+v", trigger, response.Code, *record, want)
		}
	}
}
