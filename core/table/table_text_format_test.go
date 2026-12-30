package table_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxkeys"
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
	return formattedTableIn(t, "en", cols...)
}

// formattedTableIn is formattedTable as a reader of locale gets it.
func formattedTableIn(t *testing.T, locale string, cols ...table.IColumnResolvable[formattedRow]) string {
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
	request := httptest.NewRequest(http.MethodGet, "/orders/table/data", nil)
	mux.ServeHTTP(recorder, request.WithContext(context.WithValue(request.Context(), ctxkeys.Locale, locale)))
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

// A date column showed "9 Mar 2026" whatever the reader's language, beside
// numbers written the way that language writes them. The time stays that of
// the app's zone, and a layout of the column's own is Go's.
func TestDateColumnsReadInTheReadersLanguage(t *testing.T) {
	paid := time.Date(2026, 3, 9, 15, 4, 0, 0, time.UTC).In(apptest.Config().GetLocation())
	arabic := strings.NewReplacer("0", "٠", "1", "١", "2", "٢", "3", "٣", "4", "٤", "5", "٥", "6", "٦", "7", "٧", "8", "٨", "9", "٩")
	for locale, want := range map[string]string{
		"en": paid.Format("2 Jan 2006, 15:04"),
		"fr": paid.Format("2 mars 2006, 15:04"),
		"ja": paid.Format("2006年1月2日 15:04"),
		"ar": arabic.Replace(paid.Format("2 مارس 2006، 15:04")),
	} {
		body := formattedTableIn(t, locale, columns.NewText[formattedRow]("Paid").DateTime())
		if cell := cellMarkup(t, body, "Paid"); !strings.Contains(cell, want) {
			t.Errorf("the Paid cell should show %q in %s, got %s", want, locale, cell)
		}
		body = formattedTableIn(t, locale, columns.NewText[formattedRow]("Paid").DateTime("Jan 2 15:04"))
		if cell, want := cellMarkup(t, body, "Paid"), paid.Format("Jan 2 15:04"); !strings.Contains(cell, want) {
			t.Errorf("with its own layout the Paid cell should show %q in %s, got %s", want, locale, cell)
		}
	}
}
