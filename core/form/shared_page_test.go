package form_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type sharedPageLine struct {
	ID   uint
	Text string
}

type sharedPageModel struct {
	ID    uint
	Name  string
	Items []sharedPageLine
}

// A form that shares its page is morphed into every answer it gets, and its
// messages are found by their ids: a live update, a refused save, a refresh and
// a save's fresh form have the ids its page was given.
func TestAFormThatSharesItsPageKeepsItsIDsInEveryAnswer(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[sharedPageModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []sharedPageModel{{ID: 1, Name: "Ada", Items: []sharedPageLine{{ID: 1, Text: "one"}, {ID: 2, Text: "two"}}}}
	resolvable := form.NewFormResolvable("people/{id}", form.New[sharedPageModel](slicedriver.New(&rows, nil)).
		ID("person").Operation("edit").RerenderAfterSubmit().Schema(
		fields.NewInput[sharedPageModel]("Name").Required().Live(),
		repeater.NewRepeater[sharedPageModel]("Items").Schema(fields.NewInput[sharedPageModel]("Text")),
	))
	resolvable.SharePage("/people/edit")
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	body, cookies := fillForm(t, mux, "/people/1/form")
	for _, step := range []struct {
		name, route string
		changes     url.Values
		status      int
	}{
		{name: "the page"},
		{"a live update", "/live", url.Values{"Name": {""}}, http.StatusUnprocessableEntity},
		{"a refused save", "/action", url.Values{"Name": {""}}, http.StatusUnprocessableEntity},
		{"a refresh", "", nil, http.StatusUnprocessableEntity},
		{"a save", "/action", url.Values{"Name": {"Grace"}}, http.StatusOK},
	} {
		if step.status != 0 {
			answer := browserSubmit(t, mux, "/people/1/form"+step.route+"?feid=person", "/people/1", body, cookies, step.changes)
			if answer.Code != step.status {
				t.Fatalf("%s answered %d, want %d", step.name, answer.Code, step.status)
			}
			body, cookies = answer.Body.String(), keepCookies(cookies, answer)
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		for name, id := range map[string]string{"Name": "people-edit-Name", "Items[1].Text": "people-edit-Items_1_Text"} {
			control := doc.Find(`input[name="` + name + `"]`)
			if got := control.AttrOr("id", ""); got != id || doc.Find(`label[for="`+id+`"]`).Length() != 1 {
				t.Errorf("%s: %s has the id %q, want %q with a label", step.name, name, got, id)
			}
			if message := control.AttrOr("aria-describedby", id+"-error"); message != id+"-error" {
				t.Errorf("%s: %s names its message %q", step.name, name, message)
			}
		}
		if refused := step.status == http.StatusUnprocessableEntity; refused && doc.Find("#people-edit-Name-error").Text() == "" {
			t.Errorf("%s shows no message for Name", step.name)
		}
	}
	if rows[0].Name != "Grace" {
		t.Errorf("the save stored %q", rows[0].Name)
	}
}

// Two forms of one definition had the same element id, which live updates and
// the form's own scripts find it by. One the app chose stays.
func TestAFormThatSharesItsPageHasAnElementIDOfItsOwn(t *testing.T) {
	definition := form.New[sharedPageModel](nil)
	first, second := form.NewFormResolvable("first", definition), form.NewFormResolvable("second", definition)
	first.SharePage("first")
	second.SharePage("second")
	if definition.GetFEID() == first.GetFEID() || first.GetFEID() == second.GetFEID() {
		t.Errorf("the definition's id is %q, its forms' %q and %q", definition.GetFEID(), first.GetFEID(), second.GetFEID())
	}

	chosen := form.NewFormResolvable("chosen", form.New[sharedPageModel](nil).ID("person"))
	chosen.SharePage("chosen")
	if chosen.GetFEID() != "person" {
		t.Errorf("the id the app chose became %q", chosen.GetFEID())
	}
}
