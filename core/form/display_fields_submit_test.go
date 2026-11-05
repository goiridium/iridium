package form_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/display"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// displayedValues returns the text of each display field's value in body, by
// its label.
func displayedValues(t *testing.T, body string) map[string]string {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	shown := map[string]string{}
	doc.Find(".ir-display").Each(func(_ int, wrapper *goquery.Selection) {
		label := squash(wrapper.Find(".ir-field-label").First().Text())
		if _, seen := shown[label]; !seen {
			shown[label] = squash(wrapper.Find(".ir-display-value").First().Text())
		}
	})
	return shown
}

// checkShowsTheRecord fails unless body shows the display harness's record.
func checkShowsTheRecord(t *testing.T, when, body string) {
	t.Helper()
	shown := displayedValues(t, body)
	for label, want := range map[string]string{
		"City name":  "Toronto",
		"Population": "2,794,356 people",
		"Price":      "$1,234.50",
		"Founded":    "6 Mar 1834",
		"Status":     "Active",
		"Brand":      "#1e3a8a",
		"Note":       "No note",
	} {
		if shown[label] != want {
			t.Errorf("%s, %s shows %q, want %q", when, label, shown[label], want)
		}
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if rows := doc.Find("table.ir-display-key-value tbody tr").Length(); rows != 2 {
		t.Errorf("%s, the key-value field shows %d rows, want 2", when, rows)
	}
	if items := doc.Find("li.ir-display-repeater-item").Length(); items != 2 {
		t.Errorf("%s, the repeater shows %d items, want 2", when, items)
	}
	if doc.Find(`img[src="/storage/logo.png"]`).Length() != 1 {
		t.Errorf("%s, the image is missing", when)
	}
}

// A form holding every kind of display field beside an input works like any
// other form: a live update, a save, a second save from the form the save
// re-rendered, and a refused save each answer as they would without the
// display fields, change only the input, and show the record's values after.
func TestAFormWithDisplayFieldsSubmitsLikeAnyOther(t *testing.T) {
	h := newDisplayHarness(t)
	const action, live, page = "/display/1/form/action?feid=display", "/display/1/form/live?feid=display", "/display/1/edit"
	body, cookies := fillForm(t, h.mux, "/display/1/form")
	checkShowsTheRecord(t, "on the form as loaded", body)
	if values := browserValues(t, body); len(values) == 0 || values.Get("Title") != "Old title" {
		t.Fatalf("the browser would send %v; want the Title input's value", values)
	}
	for name := range browserValues(t, body) {
		if name != "Title" && name != form.StateFieldName && name != form.MetaFieldName && !strings.HasPrefix(name, "_") {
			t.Errorf("the form renders a control named %q a browser would submit; display fields render none", name)
		}
	}

	updated := browserSubmit(t, h.mux, live, page, body, cookies, url.Values{"Title": {"Typing"}})
	if updated.Code != http.StatusOK {
		t.Fatalf("live update: status %d, body %q", updated.Code, firstBodyLine(updated.Body.String()))
	}
	cookies = keepCookies(cookies, updated)
	if !displayRecordsEqual(h.rows[0], displayRecord()) {
		t.Fatalf("a live update changed the record: %+v", h.rows[0])
	}

	saved := browserSubmit(t, h.mux, action, page, body, cookies, url.Values{"Title": {"New title"}})
	if saved.Code != http.StatusOK {
		t.Fatalf("save: status %d, body %q", saved.Code, firstBodyLine(saved.Body.String()))
	}
	cookies = keepCookies(cookies, saved)
	want := displayRecord()
	want.Title = "New title"
	if !displayRecordsEqual(h.rows[0], want) {
		t.Fatalf("the save stored %+v\nwant %+v", h.rows[0], want)
	}
	checkShowsTheRecord(t, "on the form the save re-rendered", saved.Body.String())

	again := browserSubmit(t, h.mux, action, page, saved.Body.String(), cookies, url.Values{"Title": {"Newer title"}})
	if again.Code != http.StatusOK {
		t.Fatalf("second save: status %d, body %q", again.Code, firstBodyLine(again.Body.String()))
	}
	cookies = keepCookies(cookies, again)
	want.Title = "Newer title"
	if !displayRecordsEqual(h.rows[0], want) {
		t.Fatalf("the second save stored %+v\nwant %+v", h.rows[0], want)
	}

	refused := browserSubmit(t, h.mux, action, page, again.Body.String(), cookies, url.Values{"Title": {""}})
	if refused.Code != http.StatusUnprocessableEntity {
		t.Fatalf("a save leaving the required Title empty: status %d, want 422; body %q", refused.Code, firstBodyLine(refused.Body.String()))
	}
	if !displayRecordsEqual(h.rows[0], want) {
		t.Fatalf("a refused save changed the record: %+v", h.rows[0])
	}
	checkShowsTheRecord(t, "on the form a refused save re-rendered", refused.Body.String())
}

// A create form can hold display fields too: there is no record yet, so they
// show their placeholders, and the save creates the record from the inputs.
func TestACreateFormWithDisplayFieldsCreatesTheRecord(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[displayModel]()
	viewdefaults.RegisterDefaultViews()
	var rows []displayModel
	definition := form.NewForm[displayModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("new-display").
		Operation("create").
		Schema(
			layout.NewCardResolvable[displayModel]("New").Schema(
				display.NewTextResolvable[displayModel]("Name").Placeholder("Not named yet"),
				display.NewTextResolvable[displayModel]("Founded").Date().Placeholder("No date"),
				display.NewBadgeResolvable[displayModel]("Status").Placeholder("No status"),
				display.NewIconResolvable[displayModel]("Featured"),
				display.NewImageResolvable[displayModel]("Logo").Placeholder("No logo"),
				display.NewColorResolvable[displayModel]("Brand"),
				display.NewKeyValueResolvable[displayModel]("Meta").Placeholder("No facts"),
				display.NewRepeaterResolvable[displayModel]("Items").Placeholder("No items").Schema(
					display.NewTextResolvable[displayModel]("Title"),
				),
				components.NewInputResolvable[displayModel, string]("Title").Required(),
			),
		).
		Action(func(ctx *ctxForm.FormSubmit[displayModel]) error {
			_, err := ctx.Save()
			return err
		})
	mux := http.NewServeMux()
	form.RegisterRoutes(form.NewFormResolvable("displays", definition), wrapper.NewGeneralMux(mux))

	body, cookies := fillForm(t, mux, "/displays/form")
	shown := displayedValues(t, body)
	for label, want := range map[string]string{"Name": "Not named yet", "Founded": "No date", "Status": "No status", "Logo": "No logo"} {
		if shown[label] != want {
			t.Errorf("before the record exists, %s shows %q, want %q", label, shown[label], want)
		}
	}
	for _, placeholder := range []string{"No facts", "No items"} {
		if !strings.Contains(body, placeholder) {
			t.Errorf("before the record exists, the form does not show %q", placeholder)
		}
	}

	created := browserSubmit(t, mux, "/displays/form/action?feid=new-display", "/displays/create", body, cookies, url.Values{"Title": {"Fresh"}})
	if created.Code != http.StatusOK {
		t.Fatalf("create: status %d, body %q", created.Code, firstBodyLine(created.Body.String()))
	}
	if len(rows) != 1 {
		t.Fatalf("create stored %d records, want 1", len(rows))
	}
	got := rows[0]
	got.ID = 0
	if !displayRecordsEqual(got, displayModel{Title: "Fresh"}) && !displayRecordsEqual(got, displayModel{Title: "Fresh", Meta: []collections.Pair[string, string]{}, Items: []displayItem{}}) {
		t.Errorf("create stored %+v; want only the Title the form's input holds", rows[0])
	}
}
