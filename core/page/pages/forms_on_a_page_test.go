package pages_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/network/wrapper"
)

type ticketLine struct {
	ID      uint
	Product string
}

type ticket struct {
	ID      uint
	Name    string
	Owner   string
	Country string
	Status  string
	Due     time.Time
	Notes   string
	Open    bool
	Colour  string
	Score   float64
	File    string
	Labels  []collections.Pair[string, string]
	Lines   []ticketLine
}

// An id comes from a field's name, so the fields of a second form on a page had
// the ids of the first's: a click on its label focused the first form's input,
// and a screen reader found no name for its own. One definition is shown four
// times here: as the page's own form, in two form widgets and in the modal of
// an action.
func TestFormsOnAPageHaveIDsOfTheirOwn(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	rows := []ticket{}
	options := []collections.Pair[string, string]{collections.Option("a", "A"), collections.Option("b", "B")}
	tickets := form.New[ticket](slicedriver.New(&rows, nil)).Operation("create").Schema(
		fields.NewInput[ticket]("Name").Required(),
		fields.NewSelect[ticket]("Owner").Searchable().Options(options),
		fields.NewSelect[ticket]("Country").Native().Options(options),
		fields.NewRadio[ticket]("Status").Options(options),
		fields.NewTime[ticket]("Due"),
		tabs.NewTabContainer[ticket]("Details").Label("Details").DefaultTab("More").Schema(
			tabs.NewTab[ticket]("Text").Schema(fields.NewTextArea[ticket]("Notes"), fields.NewSwitch[ticket]("Open")),
			tabs.NewTab[ticket]("More").Schema(
				fields.NewColor[ticket]("Colour"), fields.NewRange[ticket]("Score"), fields.NewFileUpload[ticket]("File")),
		),
		repeater.NewRepeater[ticket]("Lines").MinCount(2).Schema(fields.NewInput[ticket]("Product")),
		repeater.NewKeyValue[ticket]("Labels"),
	)
	ticketsPage := pages.NewPanelFormPage[ticket]("Tickets", "/tickets", tickets).
		HeaderWidgets(formwidget.New("first", tickets), formwidget.New("team/second", tickets)).
		HeaderActions(page.NewHeaderAction[ticket]("Add one").ModalForm(tickets))
	ticketsPage.CompileRoute("")
	mux := http.NewServeMux()
	ticketsPage.RegisterRoutes(wrapper.NewGeneralMux(mux))
	get := func(target string) (string, *goquery.Document) {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(response.Body.String()))
		if err != nil || response.Code != http.StatusOK {
			t.Fatalf("GET %s: status %d, %v", target, response.Code, err)
		}
		return response.Body.String(), doc
	}

	shown, doc := get("/tickets")
	opener := doc.Find(`[hx-get$="/modal/form"]`)
	if opener.Length() != 1 {
		t.Fatalf("the page has %d buttons that open a modal, want 1", opener.Length())
	}
	modal, _ := get(opener.AttrOr("hx-get", ""))
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(shown + modal))
	if err != nil {
		t.Fatal(err)
	}
	forms := doc.Find("form")
	if forms.Length() != 4 {
		t.Fatalf("the page and its modal show %d forms, want 4", forms.Length())
	}

	count := map[string]int{}
	doc.Find("[id]").Each(func(_ int, element *goquery.Selection) { count[element.AttrOr("id", "")]++ })
	repeated := []string{}
	for id, n := range count {
		if n > 1 {
			repeated = append(repeated, id)
		}
	}
	slices.Sort(repeated)
	if len(repeated) > 0 {
		t.Errorf("%d ids are on more than one element: %q", len(repeated), repeated)
	}

	labels := 0
	for _, attribute := range []string{"for", "aria-labelledby", "aria-controls", "data-label-id"} {
		forms.Find("[" + attribute + "]").Each(func(_ int, element *goquery.Selection) {
			labels++
			id := element.AttrOr(attribute, "")
			target := doc.Find(`[id="` + id + `"]`).First()
			if target.Length() == 0 || target.Closest("form").Get(0) != element.Closest("form").Get(0) {
				t.Errorf("%s=%q doesn't lead to an element of its own form", attribute, id)
			}
		})
	}
	if labels < 4*10 {
		t.Errorf("only %d labels and controls were checked", labels)
	}

	for _, prefix := range []string{"", "first-", "team-second-", "add-one-"} {
		for _, id := range []string{"Name", "Owner-trigger", "Status", "Lines-label", "Lines_1_Product", "Details-tab-More", "File-upload-pond"} {
			if doc.Find(`form [id="`+prefix+id+`"]`).Length() != 1 {
				t.Errorf("no form has an element %q", prefix+id)
			}
		}
	}
	// DefaultTab still names a tab by its name alone.
	doc.Find("[data-default-tab]").Each(func(i int, container *goquery.Selection) {
		if got := container.AttrOr("data-default-tab", ""); got != `"More"` {
			t.Errorf("form %d opens the tab %s, want \"More\"", i, got)
		}
	})
}
