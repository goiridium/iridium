package form_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/network/wrapper"
)

// speakerModel is a person who speaks languages. It has no field for them:
// the app keeps them in a join table of its own.
type speakerModel struct {
	ID   uint
	Name string
}

// speakerApp serves the docs' many-to-many example: a form for a speaker with
// LanguageIDs, a multi-select the model has no field for. FillState ticks the
// languages spoken holds, and the Action saves the speaker, then writes what
// LanguageIDs holds to spoken.
type speakerApp struct {
	mux      *http.ServeMux
	speakers []speakerModel
	// spoken is the join table: each speaker's language IDs.
	spoken map[uint][]string
	// afterActionSaw reports whether AfterAction found a value for LanguageIDs.
	afterActionSaw bool
}

// newSpeakerApp serves an edit form at /speakers/{id} and a create form at
// /speakers for Ada, who speaks English and French. When then is set, the
// Action returns what then returns, given the languages it stored.
func newSpeakerApp(t *testing.T, then func(ctx *ctxform.FormSubmit[speakerModel], stored []string) error, configure func(*form.FormDefinitionResolvable[speakerModel])) *speakerApp {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[speakerModel]()
	viewdefaults.RegisterDefaultViews()
	app := &speakerApp{
		mux:      http.NewServeMux(),
		speakers: []speakerModel{{ID: 1, Name: "Ada"}},
		spoken:   map[uint][]string{1: {"1", "2"}},
	}
	people := slicedriver.New(&app.speakers, nil)
	speakerForm := func(operation string) *form.FormDefinitionResolvable[speakerModel] {
		definition := form.New[speakerModel](people).
			ID("speaker").
			Operation(operation).
			Schema(
				fields.NewInput[speakerModel]("Name"),
				fields.NewSelect[speakerModel]("LanguageIDs").
					Multiple().
					Options([]collections.Pair[string, string]{
						{Key: "1", Value: "English"},
						{Key: "2", Value: "French"},
						{Key: "3", Value: "Spanish"},
					}),
			).
			FillState(func(ctx *ctxform.FormSubmit[speakerModel]) error {
				speaker, err := ctx.Record()
				if err != nil || speaker == nil {
					return err
				}
				return ctx.SetStateValue("LanguageIDs", formstate.Present(app.spoken[speaker.ID]...))
			}).
			Action(func(ctx *ctxform.FormSubmit[speakerModel]) error {
				speaker, err := ctx.Save()
				if err != nil {
					return err
				}
				picked, _ := ctx.State().Get("LanguageIDs")
				app.spoken[speaker.ID] = picked.Values()
				if then != nil {
					return then(ctx, app.spoken[speaker.ID])
				}
				return nil
			}).
			AfterAction(func(ctx *ctxform.FormSubmit[speakerModel]) error {
				_, app.afterActionSaw = ctx.State().Get("LanguageIDs")
				return nil
			})
		if configure != nil {
			configure(definition)
		}
		return definition
	}
	routes := wrapper.NewGeneralMux(app.mux)
	form.RegisterRoutes(form.NewFormResolvable("speakers/{id}", speakerForm("edit")), routes)
	form.RegisterRoutes(form.NewFormResolvable("speakers", speakerForm("create")), routes)
	return app
}

// save submits the form in body as a browser does, with changes, and
// returns the response's body.
func (app *speakerApp) save(t *testing.T, action, page, body string, cookies []*http.Cookie, changes url.Values) string {
	t.Helper()
	response := browserSubmit(t, app.mux, action, page, body, cookies, changes)
	if response.Code != http.StatusOK {
		t.Fatalf("save %v: status %d, body %q", changes, response.Code, firstBodyLine(response.Body.String()))
	}
	return response.Body.String()
}

// ticked returns the languages the form in body shows ticked.
func ticked(t *testing.T, body string) []string {
	t.Helper()
	return slices.DeleteFunc(browserValues(t, body)["LanguageIDs"], func(key string) bool { return key == "" })
}

// The docs' many-to-many example reads a select the model has no field for
// after ctx.Save(). Save reset such a field at once, so the Action read
// nothing and stored no languages: Ada, who spoke English and French, spoke
// none after a rename, a swap of one language left her none, and a speaker
// created with Spanish ticked spoke none. Save now leaves the field for the
// Action to read until it returns.
func TestAnActionReadsAFormOnlyFieldAfterSaving(t *testing.T) {
	app := newSpeakerApp(t, nil, nil)
	const edit, editPage = "/speakers/1/form/action?feid=speaker", "/speakers/1/edit"

	body, cookies := fillForm(t, app.mux, "/speakers/1/form")
	app.save(t, edit, editPage, body, cookies, url.Values{"Name": {"Ada Lovelace"}})
	if got := app.spoken[1]; !slices.Equal(got, []string{"1", "2"}) {
		t.Errorf("after a rename, Ada speaks %q; want English and French", got)
	}
	body, cookies = fillForm(t, app.mux, "/speakers/1/form")
	if got := ticked(t, body); !slices.Equal(got, []string{"1", "2"}) {
		t.Errorf("the edit page after the rename ticks %q; want English and French", got)
	}

	app.save(t, edit, editPage, body, cookies, url.Values{"LanguageIDs": {"1", "3"}})
	if got := app.spoken[1]; !slices.Equal(got, []string{"1", "3"}) {
		t.Errorf("after swapping French for Spanish, Ada speaks %q; want English and Spanish", got)
	}

	body, cookies = fillForm(t, app.mux, "/speakers/form")
	app.save(t, "/speakers/form/action?feid=speaker", "/speakers/create", body, cookies, url.Values{"Name": {"Grace"}, "LanguageIDs": {"3"}})
	if len(app.speakers) != 2 || app.speakers[1].Name != "Grace" {
		t.Fatalf("want Grace created, got %+v", app.speakers)
	}
	if got := app.spoken[app.speakers[1].ID]; !slices.Equal(got, []string{"3"}) {
		t.Errorf("Grace, created with Spanish ticked, speaks %q; want Spanish", got)
	}
}

// Save's reset of a field the model has no field for still happens, when the
// Action returns: AfterAction finds it reset, and a form that stays on the
// page shows the field as the reset leaves it, unticked here, unless the
// Action set it after saving. So does the form shown when the Action halts
// after saving. A create form that stays starts afresh. A second save from the
// form shown after the first one reads its own picks.
func TestAFormOnlyFieldIsResetWhenTheActionReturns(t *testing.T) {
	stays := func(definition *form.FormDefinitionResolvable[speakerModel]) { definition.RerenderAfterSubmit() }
	showStored := func(ctx *ctxform.FormSubmit[speakerModel], stored []string) error {
		return ctx.SetStateValue("LanguageIDs", formstate.Present(stored...))
	}

	t.Run("edit form", func(t *testing.T) {
		app := newSpeakerApp(t, nil, stays)
		const action, page = "/speakers/1/form/action?feid=speaker", "/speakers/1/edit"
		body, cookies := fillForm(t, app.mux, "/speakers/1/form")
		body = app.save(t, action, page, body, cookies, url.Values{"LanguageIDs": {"1", "3"}})
		if app.afterActionSaw {
			t.Error("AfterAction found LanguageIDs set; want it reset when the Action returned")
		}
		if got := ticked(t, body); len(got) != 0 {
			t.Errorf("the form after the save ticks %q; want none, as the reset leaves it", got)
		}
		if name := browserValues(t, body).Get("Name"); name != "Ada" {
			t.Errorf("the form after the save shows the name %q; want Ada", name)
		}
		app.save(t, action, page, body, cookies, url.Values{"LanguageIDs": {"2"}})
		if got := app.spoken[1]; !slices.Equal(got, []string{"2"}) {
			t.Errorf("after a second save picking French, Ada speaks %q; want French", got)
		}
	})

	t.Run("edit form whose action shows what it stored", func(t *testing.T) {
		app := newSpeakerApp(t, showStored, stays)
		body, cookies := fillForm(t, app.mux, "/speakers/1/form")
		body = app.save(t, "/speakers/1/form/action?feid=speaker", "/speakers/1/edit", body, cookies, url.Values{"LanguageIDs": {"1", "3"}})
		if !app.afterActionSaw {
			t.Error("AfterAction found LanguageIDs reset; want the value the Action set after saving")
		}
		if got := ticked(t, body); !slices.Equal(got, []string{"1", "3"}) {
			t.Errorf("the form after the save ticks %q; want English and Spanish, which the Action set", got)
		}
	})

	t.Run("edit form whose action halts after saving", func(t *testing.T) {
		halts := func(ctx *ctxform.FormSubmit[speakerModel], _ []string) error {
			return ctx.Halt("Ada was saved, but not her languages")
		}
		app := newSpeakerApp(t, halts, nil)
		body, cookies := fillForm(t, app.mux, "/speakers/1/form")
		response := browserSubmit(t, app.mux, "/speakers/1/form/action?feid=speaker", "/speakers/1/edit", body, cookies, url.Values{"LanguageIDs": {"1", "3"}})
		if response.Code != http.StatusUnprocessableEntity || response.Header().Get("X-Iridium-Halt") != "true" {
			t.Fatalf("halt response: %d %s", response.Code, firstBodyLine(response.Body.String()))
		}
		if got := ticked(t, response.Body.String()); len(got) != 0 {
			t.Errorf("the form after the halt ticks %q; want none, as the reset leaves it", got)
		}
	})

	t.Run("create form", func(t *testing.T) {
		app := newSpeakerApp(t, nil, stays)
		body, cookies := fillForm(t, app.mux, "/speakers/form")
		body = app.save(t, "/speakers/form/action?feid=speaker", "/speakers/create", body, cookies, url.Values{"Name": {"Grace"}, "LanguageIDs": {"3"}})
		if len(app.speakers) != 2 {
			t.Fatalf("want Grace created, got %+v", app.speakers)
		}
		if app.afterActionSaw {
			t.Error("AfterAction found LanguageIDs set; want it reset when the Action returned")
		}
		if got, name := ticked(t, body), browserValues(t, body).Get("Name"); len(got) != 0 || name != "" {
			t.Errorf("the form after the save shows %q ticking %q; want a fresh create form", name, got)
		}
	})
}
