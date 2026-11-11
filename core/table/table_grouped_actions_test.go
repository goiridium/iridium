package table

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context"
	"github.com/goiridium/iridium/core/context/ctxTable"
	tableAction "github.com/goiridium/iridium/core/table/action"
	"github.com/goiridium/iridium/core/table/config"
	"github.com/goiridium/iridium/network/wrapper"
)

type groupedActionTestModel struct {
	ID string
}

func (m groupedActionTestModel) GetID() string {
	return m.ID
}

func (m *groupedActionTestModel) SetID(id string) {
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

	menuAction := actions.NewMenuActionResolvable[*ctxTable.TableRowAction[groupedActionTestModel], groupedActionTestModel]("archive").
		Callback(func(ctx *ctxTable.TableRowAction[groupedActionTestModel]) error { return nil })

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

func TestGroupedRowActionPositionControlsActionColumns(t *testing.T) {
	grouped := &tableAction.RowGroupedActionsConcrete{}

	right := &TableInstance{
		GroupedActionPositionStr: config.GroupedActionsRight,
		TableRowInstances: []TableRowInstance{
			{GroupedActions: grouped},
		},
	}
	if right.HasLeftGroupedActions() {
		t.Fatal("right-positioned grouped actions should not create a left action column")
	}
	if !right.HasRightRowActions() {
		t.Fatal("right-positioned grouped actions should create a right action column")
	}

	left := &TableInstance{
		GroupedActionPositionStr: config.GroupedActionsLeft,
		TableRowInstances: []TableRowInstance{
			{GroupedActions: grouped},
		},
	}
	if !left.HasLeftGroupedActions() {
		t.Fatal("left-positioned grouped actions should create a left action column")
	}
	if left.HasRightRowActions() {
		t.Fatal("left-positioned grouped actions without inline row actions should not create a right action column")
	}
}

func TestRightClickContextMenuRequiresGroupedActions(t *testing.T) {
	grouped := &tableAction.RowGroupedActionsConcrete{}

	enabled := &TableRowInstance{
		GroupedActions:            grouped,
		RightClickContextMenuBool: true,
	}
	if !enabled.HasRightClickContextMenu() {
		t.Fatal("right-click context menu should be available when enabled with grouped actions")
	}

	withoutGroupedActions := &TableRowInstance{
		RightClickContextMenuBool: true,
	}
	if withoutGroupedActions.HasRightClickContextMenu() {
		t.Fatal("right-click context menu should not render without grouped actions")
	}

	disabled := &TableRowInstance{
		GroupedActions: grouped,
	}
	if disabled.HasRightClickContextMenu() {
		t.Fatal("right-click context menu should stay opt-in")
	}
}
