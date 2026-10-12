package table_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	tableFilter "github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/network/request"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// A table header action's callback saw an empty table request and no front-end
// id: its button posted a plain URL, while a row action's posts the table's
// current state. Header actions now post it too, so an export can honour the
// user's search, filters, sort and page.
func TestHeaderActionsReceiveTheTablesState(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	var seen *ctxTable.Table[renderedTableModel]
	definition := table.NewTable[renderedTableModel](d).FEID("events").
		Filters(tableFilter.NewTextFilterResolvable[renderedTableModel]("Status")).
		HeaderActions(tableAction.NewHeaderActionResolvable[renderedTableModel]("export").
			Callback(func(ctx *ctxTable.Table[renderedTableModel]) error {
				seen = ctx
				return nil
			}))
	body, _ := renderRows(t, definition)

	// The button wraps its URL in the table's state, as row actions do.
	button := regexp.MustCompile(`:hx-post="wrapServerQueryString\("([^"]*header-actions/export)"\)"`).FindStringSubmatch(body)
	if button == nil {
		t.Fatalf("the header action's button does not post the table's state: %s", body)
	}

	// What wrapServerQueryString appends for a searched, filtered, sorted,
	// paged table.
	mux := http.NewServeMux()
	definition.Actionable.Execute(wrapper.NewGeneralMux(mux))
	post := httptest.NewRequest(http.MethodPost, button[1]+"?feid=events&search=Cy&filter[Status]=shipped&sort[Status]=asc&sort_order=Status&page=2&per_page=10", nil)
	post.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, post)
	if response.Code != http.StatusOK || seen == nil {
		t.Fatalf("posting the header action: status %d, callback ran %v", response.Code, seen != nil)
	}
	if seen.TableFEID != "events" || seen.TableRequest.Search != "Cy" || seen.TableRequest.Page != 2 {
		t.Fatalf("the callback saw feid %q, search %q, page %d", seen.TableFEID, seen.TableRequest.Search, seen.TableRequest.Page)
	}
	if !hasFilter(seen.TableRequest, "Status", "shipped") || len(seen.TableRequest.Sort) != 1 || seen.TableRequest.Sort[0].Column != "Status" {
		t.Fatalf("the callback saw filters %+v and sort %+v", seen.TableRequest.Filters, seen.TableRequest.Sort)
	}
}

func hasFilter(tableRequest request.TableRequest, name, value string) bool {
	for _, filter := range tableRequest.Filters {
		if filter.Name == name && len(filter.Values) == 1 && filter.Values[0] == value {
			return true
		}
	}
	return false
}
