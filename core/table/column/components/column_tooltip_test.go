package components_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

func TestColumnTooltipResolvesAndPreservesBuilderChaining(t *testing.T) {
	column := tableComponents.NewTextColumnResolvable[inlineSelectModel, slicedriver.ArraySearchQuery[inlineSelectModel], slicedriver.ArraySortQuery[inlineSelectModel]]("Status").
		Tooltip("Current scheduling status").
		Sortable()

	resolved := column.Resolve(&ctxDriver.Column{})
	if resolved.GetTooltip() != "Current scheduling status" {
		t.Fatalf("expected resolved tooltip, got %q", resolved.GetTooltip())
	}
}

func TestColumnTooltipFnReceivesColumnContext(t *testing.T) {
	ctx := &ctxDriver.Column{}
	column := tableComponents.NewTextColumnResolvable[inlineSelectModel, slicedriver.ArraySearchQuery[inlineSelectModel], slicedriver.ArraySortQuery[inlineSelectModel]]("Status").
		TooltipFn(func(received *ctxDriver.Column) string {
			if received != ctx {
				t.Fatal("expected the resolved column context")
			}
			return "Dynamic tooltip"
		})

	if got := column.Resolve(ctx).GetTooltip(); got != "Dynamic tooltip" {
		t.Fatalf("expected dynamic tooltip, got %q", got)
	}
}
