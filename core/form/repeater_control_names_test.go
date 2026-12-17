package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type namedRowModel struct {
	ID    uint
	Items []namedRow
}

type namedRow struct {
	Text   string
	Colour string
	Number float64
	At     time.Time
	On     bool
	Many   []string
}

// A native select in a repeater row was named "Text" instead of
// "Items[0].Text". The form declares no such control, so it was refused
// whole: no row could be added or removed, and nothing could be saved.
func TestEveryFieldInARepeaterRowIsNamedAfterItsRow(t *testing.T) {
	type rowField = field.IFormFieldResolvable[namedRowModel]
	options := []collections.Pair[string, string]{{Key: "a", Value: "Alpha"}, {Key: "b", Value: "Beta"}}
	for name, build := range map[string]func() rowField{
		"input":                   func() rowField { return fields.NewInput[namedRowModel]("Text") },
		"text area":               func() rowField { return fields.NewTextArea[namedRowModel]("Text") },
		"radio":                   func() rowField { return fields.NewRadio[namedRowModel]("Text").Options(options) },
		"select":                  func() rowField { return fields.NewSelect[namedRowModel]("Text").Options(options) },
		"select, several":         func() rowField { return fields.NewSelect[namedRowModel]("Many").Options(options).Multiple() },
		"native select":           func() rowField { return fields.NewSelect[namedRowModel]("Text").Options(options).Native() },
		"native select, readonly": func() rowField { return fields.NewSelect[namedRowModel]("Text").Options(options).Native().ReadOnly() },
		"switch":                  func() rowField { return fields.NewSwitch[namedRowModel]("On") },
		"checkbox":                func() rowField { return fields.NewSwitch[namedRowModel]("On").Checkbox() },
		"colour":                  func() rowField { return fields.NewColor[namedRowModel]("Colour") },
		"range":                   func() rowField { return fields.NewRange[namedRowModel]("Number") },
		"time":                    func() rowField { return fields.NewTime[namedRowModel]("At").ShowTime() },
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[namedRowModel]()
			viewdefaults.RegisterDefaultViews()
			at := time.Date(2026, 12, 16, 9, 30, 0, 0, time.UTC)
			rows := []namedRowModel{{ID: 1, Items: []namedRow{
				{Text: "a", Colour: "#112233", Number: 1, At: at, On: true, Many: []string{"a", "b"}},
				{Text: "b", Colour: "#445566", Number: 2, At: at, Many: []string{"b"}},
			}}}
			resolvable := form.NewFormResolvable("named/{id}", form.New[namedRowModel](slicedriver.New(&rows, nil)).
				ID("named").
				Operation("edit").
				Schema(repeater.NewRepeater[namedRowModel]("Items").Schema(build())))
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

			page := httptest.NewRecorder()
			mux.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/named/1/form", nil))
			doc, err := goquery.NewDocumentFromReader(strings.NewReader(page.Body.String()))
			if err != nil || page.Code != http.StatusOK {
				t.Fatalf("render: status %d, %v", page.Code, err)
			}
			named := 0
			doc.Find("[data-repeater-card]").Each(func(index int, card *goquery.Selection) {
				prefix := []string{"Items[0].", "Items[1]."}[index]
				card.Find("[name], [data-name]").Each(func(_ int, control *goquery.Selection) {
					controlName := control.AttrOr("name", control.AttrOr("data-name", ""))
					if controlName == "q" {
						return // a select's search box, which is never submitted
					}
					named++
					if !strings.HasPrefix(controlName, prefix) {
						t.Errorf("row %d has a control named %q, want it to start with %q", index, controlName, prefix)
					}
				})
			})
			if named < 2 {
				t.Fatalf("found %d named controls, want one in each row", named)
			}

			values := submittedAsRendered(doc)
			request := httptest.NewRequest(http.MethodPost, "/named/1/form/action?feid=named", strings.NewReader(values.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			request.Header.Set("HX-Request", "true")
			for _, cookie := range page.Result().Cookies() {
				request.AddCookie(cookie)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("save: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
			}
		})
	}
}

// submittedAsRendered is what a browser submits for a rendered form: every
// enabled, named control with its value.
func submittedAsRendered(doc *goquery.Document) url.Values {
	values := url.Values{}
	doc.Find("form input[name], form textarea[name], form select[name]").Each(func(_ int, control *goquery.Selection) {
		if _, disabled := control.Attr("disabled"); disabled || control.AttrOr("name", "") == "q" {
			return
		}
		value := control.AttrOr("value", "")
		switch goquery.NodeName(control) {
		case "textarea":
			value = control.Text()
		case "select":
			value = control.Find("option[selected]").AttrOr("value", "")
		}
		switch control.AttrOr("type", "") {
		case "button", "submit", "reset", "file":
			return
		case "checkbox", "radio":
			if _, checked := control.Attr("checked"); !checked {
				return
			}
		}
		values.Add(control.AttrOr("name", ""), value)
	})
	return values
}
