package table_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableAction "github.com/goiridium/iridium/core/table/action"
	"github.com/goiridium/iridium/network/wrapper"
)

// RowIndex is promised to row and menu action callbacks, but only the render
// set it: every callback saw 0. Each row's buttons now post their row's index,
// read back as a hint (a malformed or negative one is 0).
func TestRowAndMenuActionsReceiveTheirRowIndex(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	seen := map[string]int{}
	record := func(name string) func(*ctxTable.TableRowAction[renderedTableModel]) error {
		return func(ctx *ctxTable.TableRowAction[renderedTableModel]) error {
			seen[name] = ctx.RowIndex
			return nil
		}
	}
	definition := table.NewTable[renderedTableModel](d).FEID("events").
		RowActions(tableAction.NewRowActionResolvable[renderedTableModel]("archive").Driver(d).Callback(record("archive"))).
		RightClickContextMenu().
		GroupedActions(tableAction.NewRowGroupedActionsResolvable[renderedTableModel]().MenuActions(
			actions.NewMenuActionResolvable[*ctxTable.TableRowAction[renderedTableModel], renderedTableModel]("pin").Callback(record("pin"))))
	_, byID := renderRows(t, definition)

	// The markup is unescaped, so look inside each button's tag.
	for name, path := range map[string]string{"archive": "/table/actions/2/archive", "pin": "/menu-actions/pin"} {
		at := strings.Index(byID["2"], path)
		start, end := strings.LastIndex(byID["2"][:max(at, 0)], "<button"), strings.Index(byID["2"][max(at, 0):], ">")
		if at < 0 || start < 0 || end < 0 || !strings.Contains(byID["2"][start:at+end], `"_row_index": 1`) {
			t.Fatalf("the %s button on the second row posts no row index 1: %q", name, byID["2"])
		}
	}

	mux := http.NewServeMux()
	definition.Actionable.Execute(wrapper.NewGeneralMux(mux))
	post := func(target, index string) int {
		request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(url.Values{"_row_index": {index}}.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("HX-Request", "true")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response.Code
	}
	archive := regexp.MustCompile(`"([^"]*/table/actions/2/archive)"`).FindStringSubmatch(byID["2"])
	pin := regexp.MustCompile(`"([^"]*/2/[^"]*pin)"`).FindStringSubmatch(byID["2"])
	if archive == nil || pin == nil {
		t.Fatalf("no action routes on the second row: %q", byID["2"])
	}
	if code := post(archive[1], "1"); code != http.StatusOK || seen["archive"] != 1 {
		t.Fatalf("row action: status %d, RowIndex %d; want 1", code, seen["archive"])
	}
	if code := post(pin[1], "1"); code != http.StatusOK || seen["pin"] != 1 {
		t.Fatalf("menu action: status %d, RowIndex %d; want 1", code, seen["pin"])
	}
	if code := post(archive[1], "-4"); code != http.StatusOK || seen["archive"] != 0 {
		t.Fatalf("a negative row index: status %d, RowIndex %d; want 0", code, seen["archive"])
	}
}
