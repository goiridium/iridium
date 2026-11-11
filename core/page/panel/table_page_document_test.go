package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/page/panel"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
)

type documentRow struct {
	ID   uint
	Name string
}

func (r documentRow) GetID() uint { return r.ID }

func renderTablePage(t *testing.T, page *panel.TablePage[documentRow]) string {
	t.Helper()
	defaults.RegisterDefaultViews()
	component, err := page.GetComponent(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/orders", nil))
	if err != nil {
		t.Fatal(err)
	}
	var rendered strings.Builder
	if err := component.Render(httptest.NewRequest(http.MethodGet, "/orders", nil).Context(), &rendered); err != nil {
		t.Fatal(err)
	}
	return rendered.String()
}

// A standalone table page returned its table as a bare fragment, with no
// HTML document and no View hook, unlike a standalone form page. It renders
// the table in the base page document, and View overrides it.
func TestAStandaloneTablePageRendersADocument(t *testing.T) {
	rows := []documentRow{{ID: 1, Name: "Ada"}}
	newPage := func() *panel.TablePage[documentRow] {
		definition := table.NewTable[documentRow](slicedriver.NewSliceDriver(&rows, nil)).FEID("orders").
			Columns(tableComponents.NewTextColumnResolvable[documentRow]("Name"))
		return panel.NewTablePage[documentRow]("Orders", "/orders", definition)
	}

	if markup := renderTablePage(t, newPage()); !strings.Contains(strings.ToLower(markup), "<html") || !strings.Contains(markup, "Ada") {
		t.Fatalf("a standalone table page is not a document with its table: %.300s", markup)
	}

	custom := newPage().View(func(w http.ResponseWriter, r *http.Request, table templ.Component) (templ.Component, error) {
		return templ.Join(templ.Raw(`<main data-custom-view>`), table, templ.Raw(`</main>`)), nil
	})
	if markup := renderTablePage(t, custom); !strings.Contains(markup, "data-custom-view") || !strings.Contains(markup, "Ada") {
		t.Fatalf("View was not used: %.300s", markup)
	}
}

// A panel table page's View renders its content inside the panel page.
func TestAPanelTablePageUsesItsView(t *testing.T) {
	rows := []documentRow{{ID: 1, Name: "Ada"}}
	definition := table.NewTable[documentRow](slicedriver.NewSliceDriver(&rows, nil)).FEID("orders").
		Columns(tableComponents.NewTextColumnResolvable[documentRow]("Name"))
	page := panel.NewPanelTablePage[documentRow]("Orders", "/orders", definition).
		View(func(w http.ResponseWriter, r *http.Request, table templ.Component) (templ.Component, error) {
			return templ.Join(templ.Raw(`<section data-custom-view>`), table, templ.Raw(`</section>`)), nil
		})
	response, panicked := servePage(t, page, http.MethodGet, "/orders")
	if panicked != nil {
		t.Fatalf("serving the page panicked: %v", panicked)
	}
	if body := response.Body.String(); response.Code != http.StatusOK || !strings.Contains(body, "data-custom-view") || !strings.Contains(body, "Ada") {
		t.Fatalf("status %d: the panel table page didn't use its View: %.300s", response.Code, body)
	}
}
