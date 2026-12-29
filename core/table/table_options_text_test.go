package table_test

import (
	stdcontext "context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/column/columns/config"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/wrapper"
)

type ticketRow struct {
	ID       uint
	Status   string
	Previous string
	Priority int
	Seats    int
	Paid     bool
}

var ticketStatuses = []collections.Pair[string, string]{
	collections.Option("open", "Open"),
	collections.Option("on_hold", "On hold"),
	collections.Option("", "No status"),
}

// A text or badge column showed the key it stores ("on_hold"), whatever label
// the app's selects gave it. With Options it shows the label, and the key when
// it has none. Callbacks still get the key, so a badge's variant and colour
// follow it.
func TestAColumnShowsTheLabelOfItsStoredKey(t *testing.T) {
	row := ticketRow{ID: 1, Status: "on_hold", Previous: "archived", Priority: 2, Seats: 0, Paid: true}
	body := localizedTable(t, "en", "/posts/table/data", []ticketRow{row}, func(definition *table.TableDefinition[ticketRow]) {
		definition.Columns(
			columns.NewBadge[ticketRow]("Status").Options(ticketStatuses).ClickToCopy().
				VariantFn(func(ctx *ctxdriver.TableCell[ticketRow]) (config.BadgeVariant, error) {
					if ctx.Value == "on_hold" {
						return config.BadgeWarning, nil
					}
					return config.BadgePrimary, nil
				}).
				CustomColorFn(func(ctx *ctxdriver.TableCell[ticketRow]) (string, error) {
					return map[string]string{"on_hold": "#123456"}[ctx.Value], nil
				}),
			columns.NewText[ticketRow]("Previous").Options(ticketStatuses),
			columns.NewText[ticketRow]("Priority").Prefix("P: ").Options([]collections.Pair[string, string]{
				collections.Option("1", "Low"), collections.Option("2", "High"),
			}),
			columns.NewText[ticketRow]("Seats").Numeric().Options([]collections.Pair[string, string]{
				collections.Option("0", "Unlimited"),
			}),
			columns.NewText[ticketRow]("Paid").Options([]collections.Pair[string, string]{
				collections.Option("true", "Paid"), collections.Option("false", "Owing"),
			}),
		)
	})
	for key, texts := range map[string][]string{
		"Status":   {">On hold<", `data-copy-value="On hold"`, "ir-badge-warning", "#123456"},
		"Previous": {">archived<"},
		"Priority": {">P: High<"},
		"Seats":    {">Unlimited<"},
		"Paid":     {">Paid<"},
	} {
		wantCell(t, body, key, texts...)
	}

	body = localizedTable(t, "en", "/posts/table/data", []ticketRow{{ID: 1, Status: "", Previous: "", Seats: 1500}}, func(definition *table.TableDefinition[ticketRow]) {
		definition.Columns(
			columns.NewBadge[ticketRow]("Status").Options(ticketStatuses),
			columns.NewText[ticketRow]("Previous").Options(ticketStatuses[:1]).Placeholder("none"),
			columns.NewText[ticketRow]("Seats").Numeric().Options([]collections.Pair[string, string]{
				collections.Option("0", "Unlimited"),
			}),
			columns.NewText[ticketRow]("Priority").Options(ticketStatuses).
				StateFn(func(string, *ctxdriver.TableCell[ticketRow]) (string, error) { return "open", nil }),
		)
	})
	for key, text := range map[string]string{
		"Status": ">No status<", "Previous": ">none<", "Seats": ">1,500<", "Priority": ">Open<",
	} {
		wantCell(t, body, key, text)
	}
}

// A value of nothing but spaces or invisible characters is an empty one: a
// text cell shows its Placeholder and a badge cell no badge, unless an option
// labels the value.
func TestAValueThatShowsNothingLeavesItsCellEmpty(t *testing.T) {
	for name, blank := range map[string]string{
		"spaces": "  ", "no-break space": "\u00A0", "zero-width space": "\u200B", "direction marks": "\u200E\u200F",
	} {
		t.Run(name, func(t *testing.T) {
			body := localizedTable(t, "en", "/posts/table/data", []ticketRow{{ID: 1, Status: blank, Previous: blank}}, func(definition *table.TableDefinition[ticketRow]) {
				definition.Columns(columns.NewText[ticketRow]("Status").Prefix("#").Placeholder("none"), columns.NewBadge[ticketRow]("Previous"))
			})
			wantCell(t, body, "Status", ">none<")
			if cell := cellMarkup(t, body, "Previous"); strings.Contains(cell, "ir-badge") {
				t.Errorf("a badge is drawn around nothing: %s", cell)
			}
			labelled := []collections.Pair[string, string]{collections.Option(blank, "Unknown")}
			body = localizedTable(t, "en", "/posts/table/data", []ticketRow{{ID: 1, Status: blank, Previous: blank}}, func(definition *table.TableDefinition[ticketRow]) {
				definition.Columns(columns.NewText[ticketRow]("Status").Options(labelled), columns.NewBadge[ticketRow]("Previous").Options(labelled))
			})
			wantCell(t, body, "Status", ">Unknown<")
			wantCell(t, body, "Previous", ">Unknown<")
		})
	}
}

// OptionsFn answers for each request, once for all its rows, so labels can be
// in the reader's language or come from the database. Its error fails the
// request, as any callback's does.
func TestAColumnsOptionsFnAnswersOncePerRequest(t *testing.T) {
	calls := 0
	rows := []ticketRow{{ID: 1, Status: "open"}, {ID: 2, Status: "open"}, {ID: 3, Status: "on_hold"}}
	body := localizedTable(t, "fr", "/posts/table/data", rows, func(definition *table.TableDefinition[ticketRow]) {
		definition.Columns(columns.NewText[ticketRow]("Status").OptionsFn(func(ctx *ctxdriver.Column) ([]collections.Pair[string, string], error) {
			calls++
			return []collections.Pair[string, string]{collections.Option("open", i18n.T(ctx, "ui.table.filters"))}, nil
		}))
	})
	want := i18n.T(stdcontext.WithValue(stdcontext.Background(), ctxkeys.Locale, "fr"), "ui.table.filters")
	if got := strings.Count(body, ">"+want+"<"); got != 2 || calls != 1 {
		t.Errorf("%d cells show %q after %d calls, want 2 after one", got, want, calls)
	}

	defaults.RegisterDefaultViews()
	definition := table.New[ticketRow](slicedriver.New(&rows, nil)).ID("posts").Columns(
		columns.NewBadge[ticketRow]("Status").OptionsFn(func(*ctxdriver.Column) ([]collections.Pair[string, string], error) {
			return nil, errors.New("labels are offline")
		}))
	mux := http.NewServeMux()
	table.NewTableResolvable("/posts", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/posts/table/data", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status %d after OptionsFn failed, want 500", recorder.Code)
	}
}

// wantCell checks that the first row's cell of the column key has each of
// texts in its markup.
func wantCell(t *testing.T, body, key string, texts ...string) {
	t.Helper()
	cell := strings.Join(strings.Fields(cellMarkup(t, body, key)), " ")
	cell = strings.ReplaceAll(strings.ReplaceAll(cell, "> ", ">"), " <", "<")
	for _, text := range texts {
		if !strings.Contains(cell, text) {
			t.Errorf("the %s cell should have %s, got %s", key, text, cell)
		}
	}
}
