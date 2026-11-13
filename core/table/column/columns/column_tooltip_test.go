package columns_test

import (
	"testing"

	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/column/columns"
)

func TestColumnTooltipResolvesAndPreservesBuilderChaining(t *testing.T) {
	column := columns.NewTextColumnResolvable[inlineSelectModel]("Status").
		Tooltip("Current scheduling status").
		Sortable()

	resolved := column.Resolve(&ctxDriver.Column{})
	if resolved.GetTooltip() != "Current scheduling status" {
		t.Fatalf("expected resolved tooltip, got %q", resolved.GetTooltip())
	}
}

func TestColumnTooltipFnReceivesColumnContext(t *testing.T) {
	ctx := &ctxDriver.Column{}
	column := columns.NewTextColumnResolvable[inlineSelectModel]("Status").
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
