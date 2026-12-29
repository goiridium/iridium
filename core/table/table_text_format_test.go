package table_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

type formattedRow struct {
	ID       uint
	Paid     time.Time
	Total    float64
	Note     string
	Empty    string
	Quantity int
}

type formattedCell = ctxdriver.TableCell[formattedRow]

func formattedTable(t *testing.T, cols ...table.IColumnResolvable[formattedRow]) string {
	t.Helper()
	defaults.RegisterDefaultViews()
	rows := []formattedRow{{
		ID: 1, Paid: time.Date(2026, 3, 9, 15, 4, 0, 0, time.UTC), Total: 1234.5,
		Note: "a note that runs on for a while", Quantity: 3,
	}}
	definition := table.New[formattedRow](slicedriver.New(&rows, nil)).ID("orders").Columns(cols...)
	mux := http.NewServeMux()
	table.NewTableResolvable("/orders", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/orders/table/data", nil))
	return responseBody(t, recorder)
}

// A text column showed its value as the driver gave it: a time as its whole
// timestamp, an amount as a bare number. The formats a display text field
// has (Date, DateTime, Money, Limit, Prefix, Suffix, Placeholder) had to be
// written by hand in a StateFn.
func TestTextColumnFormatsItsValuesAsADisplayTextFieldDoes(t *testing.T) {
	body := formattedTable(t,
		columns.NewText[formattedRow]("Paid").Date(),
		columns.NewText[formattedRow]("Total").Money("USD"),
		columns.NewText[formattedRow]("Note").Limit(6),
		columns.NewText[formattedRow]("Quantity").Prefix("x").Suffix(" units"),
		columns.NewText[formattedRow]("Empty").Placeholder("none"),
	)
	for key, want := range map[string]string{
		"Paid":     "9 Mar 2026",
		"Total":    "$1,234.50",
		"Note":     `title="a note that runs on for a while"`,
		"Quantity": "x3 units",
		"Empty":    "none",
	} {
		if cell := cellMarkup(t, body, key); !strings.Contains(cell, want) {
			t.Errorf("the %s cell should show %q, got %s", key, want, cell)
		}
	}
	if cell := cellMarkup(t, body, "Note"); strings.Contains(cell, ">a note that runs on for a while<") {
		t.Errorf("Limit(6) left the Note cell whole: %s", cell)
	}
	if cell := cellMarkup(t, body, "Paid"); strings.Contains(cell, "title=") {
		t.Errorf("a cell shown whole has a title: %s", cell)
	}
}

// A value's right-to-left override ends before the column's own text: its
// Prefix and Suffix, and the ellipsis of Limit, read the way they are written.
func TestAnOverrideInAValueEndsBeforeTheColumnsText(t *testing.T) {
	name := func(string, *formattedCell) (string, error) { return "\u202egnp.exe", nil }
	body := formattedTable(t,
		columns.NewText[formattedRow]("Note").StateFn(name).Prefix("[").Suffix("] CAD"),
		columns.NewText[formattedRow]("Empty").StateFn(name).Limit(4),
	)
	for key, want := range map[string]string{
		"Note":  "[\u202egnp.exe\u202c] CAD",
		"Empty": "\u202egn\u202c…",
	} {
		if cell := cellMarkup(t, body, key); !strings.Contains(cell, want) {
			t.Errorf("the %s cell is %s, want %+q in it", key, cell, want)
		}
	}
}

// DateTime shows the time of day too, in the app's time zone, with a layout
// of the column's own.
func TestTextColumnDateTimeTakesALayout(t *testing.T) {
	body := formattedTable(t,
		columns.NewText[formattedRow]("Paid").DateTime("2006-01-02 15:04"),
	)
	want := time.Date(2026, 3, 9, 15, 4, 0, 0, time.UTC).In(apptest.Config().GetLocation()).Format("2006-01-02 15:04")
	if cell := cellMarkup(t, body, "Paid"); !strings.Contains(cell, want) {
		t.Errorf("the Paid cell should show %s, the time in the app's zone, got %s", want, cell)
	}
}

// A click-to-copy cell copies the text it shows. The stored value reads
// differently: an amount is a bare number, and a date a timestamp, which can
// fall on the day before.
func TestAClickToCopyCellCopiesTheTextItShows(t *testing.T) {
	body := formattedTable(t,
		columns.NewText[formattedRow]("Paid").Date().ClickToCopy(),
		columns.NewText[formattedRow]("Total").Money("USD").ClickToCopy(),
		columns.NewText[formattedRow]("Note").Limit(6).ClickToCopy(),
		columns.NewText[formattedRow]("Quantity").Prefix("x").Suffix(" units").ClickToCopy(),
		columns.NewText[formattedRow]("Empty").Placeholder("none").ClickToCopy(),
	)
	for key, want := range map[string]string{
		"Paid":     "9 Mar 2026",
		"Total":    "$1,234.50",
		"Note":     "a note that runs on for a while",
		"Quantity": "x3 units",
		"Empty":    "",
	} {
		if cell := cellMarkup(t, body, key); !strings.Contains(cell, `data-copy-value="`+want+`"`) {
			t.Errorf("a click on the %s cell should copy %q, got %s", key, want, cell)
		}
	}
}
