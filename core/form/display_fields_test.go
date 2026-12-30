package form_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium-icons/icon/icons"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
)

type displayItem struct {
	Title string
	Score int
}

type displayModel struct {
	ID         uint
	Name       string
	Population int
	Price      float64
	Founded    time.Time
	Bio        string
	Website    string
	Tags       []string
	Status     string
	Featured   bool
	Archived   bool
	Logo       string
	Brand      string
	Meta       []collections.Pair[string, string]
	Items      []displayItem
	Note       string
	Title      string
}

func displayRecord() displayModel {
	return displayModel{
		ID:         1,
		Name:       "Toronto",
		Population: 2794356,
		Price:      1234.5,
		Founded:    time.Date(1834, 3, 6, 15, 30, 0, 0, time.UTC),
		Bio:        "A city on the north shore of Lake Ontario",
		Website:    "https://toronto.ca",
		Tags:       []string{"lake", "transit"},
		Status:     "active",
		Featured:   true,
		Archived:   false,
		Logo:       "logo.png",
		Brand:      "#1e3a8a",
		Meta:       []collections.Pair[string, string]{{Key: "mayor", Value: "Chow"}, {Key: "province", Value: "Ontario"}},
		Items:      []displayItem{{Title: "CN Tower", Score: 9}, {Title: "Harbourfront", Score: 7}},
		Title:      "Old title",
	}
}

// displayHarness is an edit form of every display field, in a card, beside
// one required input, Title.
type displayHarness struct {
	rows       []displayModel
	resolvable *form.FormResolvable[displayModel]
	mux        *http.ServeMux
	callbacks  int
}

func newDisplayHarness(t *testing.T) *displayHarness {
	t.Helper()
	configureStatefulForms(t)
	pinAppZone(t, "America/Toronto")
	batch.RegisterUserType[displayModel]()
	viewdefaults.RegisterDefaultViews()
	h := &displayHarness{rows: []displayModel{displayRecord()}}
	count := func() { h.callbacks++ }
	definition := form.New[displayModel](slicedriver.New(&h.rows, nil)).
		ID("display").
		Operation("edit").
		RerenderAfterSubmit().
		Schema(
			layout.NewCard[displayModel]("Details").Schema(
				display.NewText[displayModel]("Name").Label("City name").Copyable(),
				display.NewText[displayModel]("Population").Numeric().Suffix(" people"),
				display.NewText[displayModel]("Price").Money("USD"),
				display.NewText[displayModel]("Founded").Date(),
				display.NewText[displayModel]("Bio").Limit(10),
				display.NewText[displayModel]("Website").URLFn(func(value string, _ *ctxform.Field[displayModel]) (string, error) { return value, nil }).OpenURLInNewTab(),
				display.NewText[displayModel]("Tags").Bulleted(),
				display.NewText[displayModel]("Note").Placeholder("No note"),
				display.NewText[displayModel]("Code").Label("Code").StateFn(func(ctx *ctxform.Field[displayModel]) (string, error) {
					count()
					name, _ := ctx.Get("Name")
					return strings.ToUpper(name[:3]), nil
				}),
				display.NewBadge[displayModel]("Status").
					FormatFn(func(value string, _ *ctxform.Field[displayModel]) (string, error) {
						count()
						return strings.ToUpper(value[:1]) + value[1:], nil
					}).
					VariantFn(func(value string, _ *ctxform.Field[displayModel]) (display.BadgeVariant, error) {
						if value == "active" {
							return display.BadgeSecondary, nil
						}
						return display.BadgeDestructive, nil
					}).
					ColorFn(func(value string, _ *ctxform.Field[displayModel]) (string, error) { return "#16a34a", nil }).
					Icon(icons.Check),
				display.NewIcon[displayModel]("Featured"),
				display.NewIcon[displayModel]("Archived"),
				display.NewImage[displayModel]("Logo").URLFn(func(value string, _ *ctxform.Field[displayModel]) (string, error) { return "/storage/" + value, nil }).Circular().Size("lg").Alt("City logo"),
				display.NewColor[displayModel]("Brand"),
				display.NewKeyValue[displayModel]("Meta").KeyLabel("Fact").ValueLabel("Answer"),
				display.NewRepeater[displayModel]("Items").Schema(
					display.NewText[displayModel]("Title"),
					display.NewText[displayModel]("Score").Suffix("/10"),
				),
				fields.NewInput[displayModel]("Title").Required(),
			),
		)
	h.resolvable = form.NewFormResolvable("display/{id}", definition)
	h.mux = http.NewServeMux()
	form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
	return h
}

func (h *displayHarness) render(t *testing.T) (*form.FormConcrete, []*http.Cookie, *goquery.Document) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/display/1/form", nil)
	request.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, h.resolvable, request)
	var markup bytes.Buffer
	for _, f := range checkpoint.FieldsArr {
		if err := f.Component().Render(context.Background(), &markup); err != nil {
			t.Fatal(err)
		}
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(markup.String()))
	if err != nil {
		t.Fatal(err)
	}
	return checkpoint, cookies, doc
}

func (h *displayHarness) save(t *testing.T, checkpoint *form.FormConcrete, cookies []*http.Cookie, submitted url.Values, extra url.Values) error {
	t.Helper()
	_, err := h.submit(t, checkpoint, cookies, submitted, extra)
	return err
}

// submit saves the form and returns it as re-rendered, with its new
// checkpoint.
func (h *displayHarness) submit(t *testing.T, checkpoint *form.FormConcrete, cookies []*http.Cookie, submitted url.Values, extra url.Values) (*form.FormConcrete, error) {
	t.Helper()
	request := statefulFormRequest[displayModel](t, http.MethodPost, "/display/1/form/action?feid=display", checkpoint, cookies, "", submitted, nil, extra)
	request.SetPathValue("id", "1")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/display/1/edit")
	return registry.ResolveConcreteWithRequest[*form.FormResolvable[displayModel], *form.FormConcrete, *ctxform.FormSubmit[displayModel]](
		httptest.NewRecorder(), request, resolvers.FormResolverAction, h.resolvable,
	)
}

// displayValue returns the value element of the display field whose label
// reads label.
func displayValue(t *testing.T, doc *goquery.Document, label string) *goquery.Selection {
	t.Helper()
	var found *goquery.Selection
	doc.Find(".ir-display").EachWithBreak(func(_ int, wrapper *goquery.Selection) bool {
		if strings.TrimSpace(wrapper.Find(".ir-field-label").First().Text()) == label {
			found = wrapper.Find(".ir-display-value").First()
			return false
		}
		return true
	})
	if found == nil || found.Length() != 1 {
		t.Fatalf("no display field labelled %q in:\n%s", label, doc.Text())
	}
	return found
}

// cellTexts joins each element's text with |.
func cellTexts(s *goquery.Selection) string {
	return strings.Join(s.Map(func(_ int, cell *goquery.Selection) string { return squash(cell.Text()) }), "|")
}

func squash(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func TestDisplayFieldsRenderTheRecord(t *testing.T) {
	h := newDisplayHarness(t)
	_, _, doc := h.render(t)

	t.Run("text", func(t *testing.T) {
		name := displayValue(t, doc, "City name")
		if got := squash(name.Text()); got != "Toronto" {
			t.Errorf("name shows %q", got)
		}
		labelID, _ := doc.Find(".ir-display .ir-field-label").First().Attr("id")
		if by, _ := name.Attr("aria-labelledby"); by != labelID || by == "" {
			t.Errorf("value aria-labelledby = %q, want its label's id %q", by, labelID)
		}
		if _, has := doc.Find(".ir-display .ir-field-label").First().Attr("for"); has {
			t.Error("a display field's label names a control with for, but it has none")
		}
		copyButton := name.Find("button.ir-display-copy")
		if value, _ := copyButton.Attr("data-copy-value"); value != "Toronto" {
			t.Errorf("copyable value copies %q, want Toronto", value)
		}
		if got := squash(displayValue(t, doc, "Population").Text()); got != "2,794,356 people" {
			t.Errorf("numeric shows %q", got)
		}
		if got := squash(displayValue(t, doc, "Price").Text()); got != "$1,234.50" {
			t.Errorf("money shows %q", got)
		}
		if got := squash(displayValue(t, doc, "Founded").Text()); got != "6 Mar 1834" {
			t.Errorf("date shows %q", got)
		}
		bio := displayValue(t, doc, "Bio").Find("span[title]")
		if got, full := squash(bio.Text()), bio.AttrOr("title", ""); got != "A city on…" || full != "A city on the north shore of Lake Ontario" {
			t.Errorf("limited text shows %q titled %q", got, full)
		}
		link := displayValue(t, doc, "Website").Find("a")
		if link.AttrOr("href", "") != "https://toronto.ca" || link.AttrOr("target", "") != "_blank" || link.AttrOr("rel", "") != "noopener noreferrer" {
			t.Errorf("link = href %q target %q rel %q", link.AttrOr("href", ""), link.AttrOr("target", ""), link.AttrOr("rel", ""))
		}
		tags := displayValue(t, doc, "Tags").Find("ul.ir-display-list[data-bulleted] li")
		if tags.Length() != 2 || squash(tags.First().Text()) != "lake" {
			t.Errorf("slice shows %d items: %q", tags.Length(), squash(tags.Text()))
		}
		note := displayValue(t, doc, "Note")
		if _, empty := note.Attr("data-empty"); !empty || squash(note.Text()) != "No note" {
			t.Errorf("empty value shows %q (data-empty %t)", squash(note.Text()), empty)
		}
		if got := squash(displayValue(t, doc, "Code").Text()); got != "TOR" {
			t.Errorf("State shows %q", got)
		}
	})

	t.Run("badge", func(t *testing.T) {
		badge := displayValue(t, doc, "Status").Find("span.ir-badge-secondary")
		if squash(badge.Text()) != "Active" {
			t.Errorf("badge shows %q, want the formatted Active with the variant its value picked", squash(badge.Text()))
		}
		if style := badge.AttrOr("style", ""); !strings.Contains(style, "#16a34a") {
			t.Errorf("badge style %q has no custom colour", style)
		}
		if badge.Find("svg").Length() != 1 {
			t.Error("badge has no icon")
		}
	})

	t.Run("icon", func(t *testing.T) {
		featured := displayValue(t, doc, "Featured").Find(".ir-display-icon")
		if featured.AttrOr("data-tone", "") != "success" || squash(featured.Find(".sr-only").Text()) != "true" {
			t.Errorf("true shows tone %q read as %q", featured.AttrOr("data-tone", ""), squash(featured.Find(".sr-only").Text()))
		}
		archived := displayValue(t, doc, "Archived").Find(".ir-display-icon")
		if archived.AttrOr("data-tone", "") != "danger" || squash(archived.Find(".sr-only").Text()) != "false" {
			t.Errorf("false shows tone %q read as %q", archived.AttrOr("data-tone", ""), squash(archived.Find(".sr-only").Text()))
		}
	})

	t.Run("image", func(t *testing.T) {
		images := displayValue(t, doc, "Logo")
		img := images.Find("img")
		if img.AttrOr("src", "") != "/storage/logo.png" || img.AttrOr("alt", "") != "City logo" {
			t.Errorf("image src %q alt %q", img.AttrOr("src", ""), img.AttrOr("alt", ""))
		}
		if _, circular := img.Attr("data-circular"); !circular || images.AttrOr("data-size", "") != "lg" {
			t.Error("image is not circular and large")
		}
	})

	t.Run("color", func(t *testing.T) {
		brand := displayValue(t, doc, "Brand")
		if style := brand.Find(".ir-display-swatch").AttrOr("style", ""); !strings.Contains(style, "#1e3a8a") {
			t.Errorf("swatch style %q", style)
		}
		if squash(brand.Text()) != "#1e3a8a" {
			t.Errorf("colour text %q", squash(brand.Text()))
		}
	})

	t.Run("key-value", func(t *testing.T) {
		table := displayValue(t, doc, "Meta").Find("table.ir-display-key-value")
		if heads := cellTexts(table.Find("thead th")); heads != "Fact|Answer" {
			t.Errorf("headings %q", heads)
		}
		rows := table.Find("tbody tr")
		if rows.Length() != 2 || cellTexts(rows.Eq(0).Children()) != "mayor|Chow" || cellTexts(rows.Eq(1).Children()) != "province|Ontario" {
			t.Errorf("rows %d: %q", rows.Length(), cellTexts(rows.Children()))
		}
		if doc.Find(`input[name^="Meta"]`).Length() != 0 {
			t.Error("the key-value display rendered inputs")
		}
	})

	t.Run("repeater", func(t *testing.T) {
		items := displayValue(t, doc, "Items").Find("li.ir-display-repeater-item")
		if items.Length() != 2 {
			t.Fatalf("repeater shows %d items", items.Length())
		}
		if got := cellTexts(items.Eq(1).Find(".ir-display-value")); got != "Harbourfront|7/10" {
			t.Errorf("second item shows %q", got)
		}
		if doc.Find("[data-repeater-remove], [data-repeater-handle], .ir-repeater-add-button-centered").Length() != 0 {
			t.Error("the display repeater rendered editing controls")
		}
		if items.Find("[data-disabled]").Length() != 0 {
			t.Error("an item's display fields look disabled")
		}
	})

	if doc.Find(`input[name="Title"]`).Length() != 1 {
		t.Error("the input beside the display fields did not render")
	}
}

// A value of nothing but spaces or invisible characters is an empty one, as in
// a table: the field shows its Placeholder, and no badge around nothing,
// unless an option labels the value.
func TestAValueThatShowsNothingShowsThePlaceholder(t *testing.T) {
	for name, blank := range map[string]string{
		"spaces": "  ", "no-break space": "\u00A0", "zero-width space": "\u200B", "direction marks": "\u200E\u200F",
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[article]()
			viewdefaults.RegisterDefaultViews()
			rows := []article{{ID: 1, Title: blank, Slug: blank, Notes: blank}}
			definition := form.New[article](slicedriver.New(&rows, nil)).ID("article").Operation("view").Schema(
				display.NewText[article]("Title").Placeholder("none"),
				display.NewBadge[article]("Slug").Placeholder("none"),
				display.NewBadge[article]("Notes").Options([]collections.Pair[string, string]{collections.Option(blank, "Unknown")}),
			)
			mux := http.NewServeMux()
			form.RegisterRoutes(form.NewFormResolvable("articles/{id}", definition), wrapper.NewGeneralMux(mux))
			body, _ := fillForm(t, mux, "/articles/1/form")
			doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			for label, want := range map[string]string{"Title": "none", "Slug": "none", "Notes": "Unknown"} {
				if got := squash(displayValue(t, doc, label).Text()); got != want {
					t.Errorf("%s shows %q, want %q", label, got, want)
				}
			}
			if badges := doc.Find("[class^='ir-badge']").Length(); badges != 1 {
				t.Errorf("%d badges, want only the labelled one", badges)
			}
		})
	}
}

// A display field is read-only: a submission carrying values for it, or a
// command adding a row or an item, never changes the record. Each case is
// sent on its own, so a refusal of one doesn't hide another.
func TestDisplayFieldsKeepTheRecordAgainstAForgedSubmission(t *testing.T) {
	addTo := func(path string) url.Values {
		meta, err := json.Marshal(formstate.SubmissionMeta{
			Version:  formstate.SubmissionMetaProtocolVersion,
			Commands: []formstate.StructuralCommand{{Type: formstate.StructuralCommandAdd, Path: path}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return url.Values{form.MetaFieldName: {string(meta)}}
	}
	// An added row is sent as a browser sends it: the add command, then a
	// save with the new row's values (then holds them).
	cases := []struct {
		name      string
		submitted url.Values
		extra     url.Values
		then      url.Values
	}{
		{"text and icon values", url.Values{"Name": {"Forged"}, "Population": {"1"}, "Featured": {"false"}}, nil, nil},
		{"a key-value row's values", url.Values{"Meta[0].Key": {"forged"}, "Meta[0].Value": {"forged"}}, nil, nil},
		{"a repeater item's values", url.Values{"Items[0].Title": {"Forged"}, "Items[0].Score": {"1"}}, nil, nil},
		{"a key-value row added", nil, addTo("Meta"), url.Values{"Meta[2].Key": {"added"}, "Meta[2].Value": {"added"}}},
		{"a repeater item added", nil, addTo("Items"), url.Values{"Items[2].Title": {"Added"}, "Items[2].Score": {"1"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newDisplayHarness(t)
			checkpoint, cookies, _ := h.render(t)
			// What an editable key-value field and repeater would send: every
			// row's current values, so the forged change is the only change.
			submitted := url.Values{"Title": {"New title"}}
			for i, pair := range displayRecord().Meta {
				submitted.Set(fmt.Sprintf("Meta[%d].Key", i), pair.Key)
				submitted.Set(fmt.Sprintf("Meta[%d].Value", i), pair.Value)
			}
			for i, item := range displayRecord().Items {
				submitted.Set(fmt.Sprintf("Items[%d].Title", i), item.Title)
				submitted.Set(fmt.Sprintf("Items[%d].Score", i), fmt.Sprint(item.Score))
			}
			for key, values := range c.submitted {
				submitted[key] = values
			}
			rerendered, err := h.submit(t, checkpoint, cookies, submitted, c.extra)
			if c.then != nil && err == nil {
				for key, values := range c.then {
					submitted[key] = values
				}
				_, err = h.submit(t, rerendered, cookies, submitted, nil)
			}

			want := displayRecord()
			got := h.rows[0]
			got.Title = want.Title
			if !displayRecordsEqual(got, want) {
				t.Fatalf("the submission changed the record (err %v):\n got %+v\nwant %+v", err, h.rows[0], want)
			}
		})
	}
}

func TestDisplayFieldsSaveOnlyTheFormsInputs(t *testing.T) {
	h := newDisplayHarness(t)
	checkpoint, cookies, _ := h.render(t)

	h.callbacks = 0
	if err := h.save(t, checkpoint, cookies, url.Values{"Title": {"New title"}}, nil); err != nil {
		t.Fatalf("save: %v", err)
	}
	want := displayRecord()
	want.Title = "New title"
	if !displayRecordsEqual(h.rows[0], want) {
		t.Fatalf("saved %+v\nwant %+v", h.rows[0], want)
	}
	if h.callbacks != 0 {
		t.Errorf("State and Format ran %d times while the form saved; they should only run when it renders", h.callbacks)
	}
}

func displayRecordsEqual(a, b displayModel) bool {
	aj, _ := json.Marshal(a)
	bj, _ := json.Marshal(b)
	return bytes.Equal(aj, bj)
}
