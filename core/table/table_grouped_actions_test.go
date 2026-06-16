package table

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type groupedActionTestModel struct {
	ID string
}

func (m groupedActionTestModel) GetId() string {
	return m.ID
}

func (m *groupedActionTestModel) SetId(id string) {
	m.ID = id
}

type groupedActionTestMux struct {
	routes []string
}

func (m *groupedActionTestMux) HandleFunc(pattern string, handler func(w http.ResponseWriter, r *http.Request)) {
	m.routes = append(m.routes, pattern)
}

func (m *groupedActionTestMux) Handle(pattern string, handler http.Handler) {
	m.routes = append(m.routes, pattern)
}

func (m *groupedActionTestMux) WithMiddleware(middleware ...func(http.Handler) http.Handler) wrapper.IMux {
	return m
}

func TestGroupedRowActionsIncludeRowIDInRoute(t *testing.T) {
	actions.RegisterActionResolvers[groupedActionTestModel]()

	menuAction := actions.NewResolvableMenuAction[*ctxTable.TableRowAction[groupedActionTestModel], groupedActionTestModel]("archive").
		Callback(func(ctx *ctxTable.TableRowAction[groupedActionTestModel]) {})

	table := NewTable[groupedActionTestModel](nil).
		GroupedActions(tableAction.NewRowGroupedActionsResolvable[groupedActionTestModel]().
			MenuActions(menuAction),
		)

	mux := &groupedActionTestMux{}
	table.Actionable.Execute(mux)

	if len(mux.routes) != 1 {
		t.Fatalf("expected one grouped action route, got %d", len(mux.routes))
	}
	if !strings.Contains(mux.routes[0], "{id}") {
		t.Fatalf("expected registered route %q to include {id}", mux.routes[0])
	}

	model := groupedActionTestModel{ID: "row-123"}
	concrete := menuAction.Resolve(&ctxTable.TableRowAction[groupedActionTestModel]{
		Context: context.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder()),
		Model:   &model,
	})

	got, _ := concrete.GetButtonBlock().AttributesMap["hx-post"].(string)
	if !strings.Contains(got, "/row-123/") {
		t.Fatalf("expected grouped action hx-post to include row id, got %q", got)
	}
	if strings.Contains(got, "{id}") {
		t.Fatalf("expected grouped action hx-post to resolve {id}, got %q", got)
	}
}
