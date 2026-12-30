package form_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
)

type minutesItem struct {
	ID   uint
	Text string
}

type minutes struct {
	ID     uint
	Title  string
	Body   string
	Reason string
	Items  []minutesItem
}

// minutesForm is an open edit form, sent the requests a browser sends: a live
// change of Title, a refresh, or a save, each naming only the fields the
// person edited.
type minutesForm struct {
	t      *testing.T
	stored []minutes
	// refused is the text the form's rules refuse.
	refused    string
	resolvable *form.FormResolvable[minutes]
	checkpoint *form.FormConcrete
	cookies    []*http.Cookie
}

// openMinutes opens the form of a record whose fields break a rule, as one
// stored before the app added the rule does. Reason shows once Title asks for
// it.
func openMinutes(t *testing.T) *minutesForm {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[minutes]()
	viewdefaults.RegisterDefaultViews()
	f := &minutesForm{t: t, refused: "Draft", stored: []minutes{{
		ID: 1, Title: "Minutes", Body: "Draft", Reason: "Draft",
		Items: []minutesItem{{ID: 11, Text: "Draft"}, {ID: 12, Text: "Agreed"}},
	}}}
	accepted := rules.NotInFn(func(ctxrules.ICtxRule) ([]string, bool) { return []string{f.refused}, true })
	f.resolvable = form.NewFormResolvable("minutes/{id}", form.New[minutes](slicedriver.New(&f.stored, nil)).
		ID("minutes").
		Operation("edit").
		RerenderAfterSubmit().
		Schema(
			fields.NewInput[minutes]("Title").Live(),
			fields.NewInput[minutes]("Body").Rules(accepted),
			fields.NewInput[minutes]("Reason").Rules(accepted).HiddenFn(func(ctx *ctxform.Field[minutes]) (bool, error) {
				title, err := ctx.Get("Title")
				return title != "Cancelled", err
			}),
			repeater.NewRepeater[minutes]("Items").Deletable().Reorderable().Schema(
				fields.NewInput[minutes]("Text").Rules(accepted, rules.Required()),
			),
		))
	open := httptest.NewRequest(http.MethodGet, "/minutes/1/form", nil)
	open.SetPathValue("id", "1")
	f.checkpoint, f.cookies = renderStatefulFormRequest(t, f.resolvable, open)
	return f
}

func (f *minutesForm) send(resolver, route string, changes url.Values, commands ...formstate.StructuralCommand) int {
	f.t.Helper()
	values := url.Values{}
	for _, shown := range shownFields(f.checkpoint.FieldsArr) {
		values.Set(shown.GetFormName(), strings.Join(shown.GetValue(), ""))
	}
	maps.Copy(values, changes)
	meta, err := json.Marshal(formstate.SubmissionMeta{
		Version:  formstate.SubmissionMetaProtocolVersion,
		Touched:  slices.Sorted(maps.Keys(changes)),
		Commands: commands,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	request := statefulFormRequest[minutes](f.t, http.MethodPost, "/minutes/1/form"+route+"?feid=minutes", f.checkpoint, f.cookies, "",
		values, nil, url.Values{form.MetaFieldName: {string(meta)}})
	request.SetPathValue("id", "1")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/minutes/1/edit")
	if route == "/live" {
		request.Header.Set("X-Iridium-Field", "Title")
	}
	recorder := httptest.NewRecorder()
	answer, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[minutes], *form.FormConcrete, *ctxform.FormSubmit[minutes]](
		recorder, request, resolver, f.resolvable)
	if err != nil {
		f.t.Fatalf("%s: %v", route, err)
	}
	f.checkpoint, f.cookies = answer, keepCookies(f.cookies, recorder)
	return recorder.Code
}

func (f *minutesForm) live(title string, changes url.Values, commands ...formstate.StructuralCommand) {
	f.t.Helper()
	sent := url.Values{"Title": {title}}
	maps.Copy(sent, changes)
	f.send(resolvers.FormResolverLive, "/live", sent, commands...)
}

func (f *minutesForm) refresh() { f.t.Helper(); f.send(resolvers.FormResolverRefresh, "", nil) }

func (f *minutesForm) save(title string, changes url.Values) int {
	f.t.Helper()
	sent := url.Values{"Title": {title}}
	maps.Copy(sent, changes)
	return f.send(resolvers.FormResolverAction, "/action", sent)
}

func (f *minutesForm) rowIDs() []string {
	for _, shown := range f.checkpoint.FieldsArr {
		if rows, ok := shown.(*repeater.RepeaterConcrete); ok {
			return rows.RepeaterStateItemIDs()
		}
	}
	return nil
}

// expectErrors checks which fields the form shows an error on.
func (f *minutesForm) expectErrors(when string, want ...string) {
	f.t.Helper()
	var got []string
	for _, shown := range shownFields(f.checkpoint.FieldsArr) {
		if len(shown.GetValidationMessages()) > 0 {
			got = append(got, shown.GetFormName())
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		f.t.Errorf("%s, the form shows errors on [%s], want [%s]", when, strings.Join(got, " "), strings.Join(want, " "))
	}
}

func shownFields(resolved []field.IField) []field.IField {
	var shown []field.IField
	for _, f := range resolved {
		if f.IsHidden() {
			continue
		}
		if layout, ok := f.(field.IFormLayout); ok {
			shown = append(shown, shownFields(layout.GetFields())...)
			continue
		}
		shown = append(shown, f)
	}
	return shown
}

// A live update checks the fields the person edited. The errors a refused
// save had shown on the others went with the next one, whatever it changed,
// though the values that failed were still there.
func TestARefusedSaveTouchesEveryFieldItChecked(t *testing.T) {
	f := openMinutes(t)

	f.live("Minutes, renamed", nil)
	f.expectErrors("before any save")

	if status := f.save("Minutes, renamed", nil); status != http.StatusUnprocessableEntity {
		t.Fatalf("the save answered %d, want 422", status)
	}
	f.expectErrors("after the refused save", "Body", "Items[0].Text")

	f.live("Minutes, renamed again", nil)
	f.expectErrors("after a live update of Title", "Body", "Items[0].Text")
	f.refresh()
	f.expectErrors("after a refresh", "Body", "Items[0].Text")

	f.live("Minutes", url.Values{"Body": {"Agreed"}})
	f.expectErrors("once Body is right", "Items[0].Text")
	f.live("Minutes", url.Values{"Body": {"Draft"}})
	f.expectErrors("once Body is wrong again", "Body", "Items[0].Text")

	// Reason wasn't on the form the save checked.
	f.live("Cancelled", nil)
	f.expectErrors("once Reason is shown", "Body", "Items[0].Text")
}

// The rows a refused save checked keep their mark wherever they move, and one
// added since has none.
func TestARowAddedAfterARefusedSaveStartsUntouched(t *testing.T) {
	f := openMinutes(t)
	f.save("Minutes", nil)
	f.expectErrors("after the refused save", "Body", "Items[0].Text")

	f.live("Minutes", nil, formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "Items"})
	rows := f.rowIDs()
	if len(rows) != 3 {
		t.Fatalf("the form holds %d rows after one is added, want 3", len(rows))
	}
	f.expectErrors("after a row is added", "Body", "Items[0].Text")

	f.live("Minutes", nil, formstate.StructuralCommand{Type: formstate.StructuralCommandReorder, Path: "Items", Order: []string{rows[2], rows[1], rows[0]}})
	f.expectErrors("after the new row takes the first one's place", "Body", "Items[2].Text")
}

// A save that succeeds ends what a refused one marked: the form stays on the
// page, and its next edits start with no field touched.
func TestASaveThatSucceedsLeavesNoFieldTouched(t *testing.T) {
	f := openMinutes(t)
	f.save("Minutes", nil)
	fixed := url.Values{"Body": {"Agreed"}, "Items[0].Text": {"Agreed"}}
	if status := f.save("Minutes", fixed); status != http.StatusOK || f.stored[0].Body != "Agreed" {
		t.Fatalf("the save answered %d and stored %+v, want 200 with Body fixed", status, f.stored[0])
	}
	f.expectErrors("after the save")

	// The rules now refuse what was just saved, and the person edits Title.
	f.refused = "Agreed"
	f.live("Minutes, renamed", nil)
	f.expectErrors("after a live update of Title")
}

// A create form that stays on the page starts another record after a save.
// That one is untouched too, whatever a refused save marked in the first.
func TestTheNextCreateFormStartsUntouched(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[minutes]()
	viewdefaults.RegisterDefaultViews()
	var stored []minutes
	mux := http.NewServeMux()
	form.RegisterRoutes(form.NewFormResolvable("minutes/create", form.New[minutes](slicedriver.New(&stored, nil)).
		ID("minutes").
		Operation("create").
		RerenderAfterSubmit().
		Schema(
			fields.NewInput[minutes]("Title").Live(),
			fields.NewInput[minutes]("Body").Required(),
		).
		Action(func(ctx *ctxform.FormSubmit[minutes]) error {
			_, err := ctx.Save()
			return err
		})), wrapper.NewGeneralMux(mux))
	const page, route = "/minutes/create", "/minutes/create/form"
	body, cookies := fillForm(t, mux, route)
	send := func(to string, changes url.Values, status int, invalid string) {
		t.Helper()
		answer := browserSubmit(t, mux, route+to+"?feid=minutes", page, body, cookies, changes)
		body, cookies = answer.Body.String(), keepCookies(cookies, answer)
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if got := doc.Find(`[aria-invalid="true"]`).AttrOr("name", ""); answer.Code != status || got != invalid {
			t.Fatalf("%s with %v answered %d with an error on %q, want %d with one on %q", to, changes, answer.Code, got, status, invalid)
		}
	}
	send("/action", url.Values{"Title": {"May"}}, http.StatusUnprocessableEntity, "Body")
	send("/live", url.Values{"Title": {"June"}}, http.StatusUnprocessableEntity, "Body")
	send("/action", url.Values{"Body": {"Agreed"}}, http.StatusOK, "")
	send("/live", url.Values{"Title": {"July"}}, http.StatusOK, "")
}
