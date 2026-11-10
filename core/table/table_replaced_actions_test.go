package table

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// The action setters replace their set of actions, but each call appended its
// actions' routes and kept the earlier ones, so an action replaced away was
// no longer rendered yet its callback still ran on a POST to its old route.
func TestReplacedTableActionsHaveNoRoute(t *testing.T) {
	rows := []tableDriverContextModel{{ID: 1}, {ID: 2}}
	ran := map[string]bool{}
	row := func(name string) *actions.ActionResolvable[*ctxTable.TableRowAction[tableDriverContextModel], *ctxTable.TableRowAction[tableDriverContextModel], tableDriverContextModel] {
		return tableAction.NewRowActionResolvable[tableDriverContextModel](name, nil).
			Callback(func(*ctxTable.TableRowAction[tableDriverContextModel]) error { ran[name] = true; return nil })
	}
	bulk := func(name string) *actions.ActionResolvable[*ctxTable.TableBulkAction[tableDriverContextModel], *ctxTable.Table[tableDriverContextModel], tableDriverContextModel] {
		return tableAction.NewBulkActionResolvable[tableDriverContextModel](name, nil).
			Callback(func(*ctxTable.TableBulkAction[tableDriverContextModel]) error { ran[name] = true; return nil })
	}
	header := func(name string) *actions.ActionResolvable[*ctxTable.Table[tableDriverContextModel], *ctxTable.Table[tableDriverContextModel], tableDriverContextModel] {
		return tableAction.NewHeaderActionResolvable[tableDriverContextModel](name).
			Callback(func(*ctxTable.Table[tableDriverContextModel]) error { ran[name] = true; return nil })
	}
	menu := func(name string) *tableAction.RowGroupedActionsResolvable[tableDriverContextModel] {
		return tableAction.NewRowGroupedActionsResolvable[tableDriverContextModel]().MenuActions(
			actions.NewMenuActionResolvable[*ctxTable.TableRowAction[tableDriverContextModel], tableDriverContextModel](name).
				Callback(func(*ctxTable.TableRowAction[tableDriverContextModel]) error { ran[name] = true; return nil }),
		)
	}

	definition := NewTable[tableDriverContextModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("orders").
		RowActions(row("delete")).RowActions(row("view")).
		BulkActions(bulk("purge")).BulkActions(bulk("export")).
		HeaderActions(header("wipe")).HeaderActions().
		GroupedActions(menu("destroy")).GroupedActions(menu("pin"))

	server := http.NewServeMux()
	mux := &recordingMux{GeneralMux: wrapper.NewGeneralMux(server)}
	definition.Actionable.Execute(mux)

	for _, replaced := range []string{"/delete", "/purge", "/wipe", "/destroy"} {
		for _, pattern := range mux.patterns {
			if strings.HasSuffix(pattern, replaced) {
				request := httptest.NewRequest(http.MethodPost, withID(strings.TrimPrefix(pattern, http.MethodPost+" "), "2"), strings.NewReader(url.Values{"ids": {`["1","2"]`}}.Encode()))
				request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				server.ServeHTTP(httptest.NewRecorder(), request)
				t.Errorf("replaced action %s still has a route (%s); callback ran: %v", replaced, pattern, ran[strings.TrimPrefix(replaced, "/")])
			}
		}
	}
	for _, kept := range []string{"/view", "/export", "/pin"} {
		mux.route(t, kept)
	}
}
