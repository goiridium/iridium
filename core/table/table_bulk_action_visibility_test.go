package table

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
)

func TestHiddenBulkActionsDoNotEnableRowSelection(t *testing.T) {
	modelDriver := tableDriverContextTestDriver{}
	hiddenAction := tableAction.NewBulkActionResolvable[tableDriverContextModel]("archive", modelDriver).
		HiddenFn(func(*ctxTable.Table[tableDriverContextModel]) bool { return true })
	definition := NewTable[tableDriverContextModel](modelDriver).
		FEID("events").
		BulkActions(hiddenAction)

	instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance[tableDriverContextModel], *ctxDriver.Column](
		httptest.NewRecorder(),
		httptest.NewRequest("GET", "/events", nil),
		resolvers.TableResolverList,
		NewTableResolvable("/events", definition),
	)
	if err != nil {
		t.Fatalf("expected table to resolve, got %v", err)
	}

	if instance.HasBulkActions() {
		t.Fatal("expected a table with only hidden bulk actions to disable bulk selection")
	}
	if len(instance.TableRowInstances) != 1 {
		t.Fatalf("expected one resolved row, got %d", len(instance.TableRowInstances))
	}
	if instance.TableRowInstances[0].IsSelectable {
		t.Fatal("expected rows to be non-selectable when every bulk action is hidden")
	}
}

func TestVisibleBulkActionStillEnablesRowSelection(t *testing.T) {
	modelDriver := tableDriverContextTestDriver{}
	hiddenAction := tableAction.NewBulkActionResolvable[tableDriverContextModel]("archive", modelDriver).Hidden()
	visibleAction := tableAction.NewBulkActionResolvable[tableDriverContextModel]("delete", modelDriver)
	definition := NewTable[tableDriverContextModel](modelDriver).
		FEID("events").
		BulkActions(hiddenAction, visibleAction)

	instance, err := bootstrap.ResolveConcreteWithRequest[*TableResolvable[tableDriverContextModel], *TableInstance[tableDriverContextModel], *ctxDriver.Column](
		httptest.NewRecorder(),
		httptest.NewRequest("GET", "/events", nil),
		resolvers.TableResolverList,
		NewTableResolvable("/events", definition),
	)
	if err != nil {
		t.Fatalf("expected table to resolve, got %v", err)
	}

	if len(instance.BulkActions) != 1 || instance.BulkActions[0].GetName() != "delete" {
		t.Fatalf("expected only the visible bulk action, got %#v", instance.BulkActions)
	}
	if !instance.TableRowInstances[0].IsSelectable {
		t.Fatal("expected rows to remain selectable when a visible bulk action exists")
	}
}
