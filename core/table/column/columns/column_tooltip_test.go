package columns_test

import (
	"testing"

	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column/columns"
)

func TestColumnTooltipResolvesAndPreservesBuilderChaining(t *testing.T) {
	column := columns.NewText[inlineSelectModel]("Status").
		Tooltip("Current scheduling status").
		Sortable()

	resolved := column.Resolve(&ctxdriver.Column{})
	if resolved.GetTooltip() != "Current scheduling status" {
		t.Fatalf("expected resolved tooltip, got %q", resolved.GetTooltip())
	}
}

func TestColumnTooltipFnReceivesColumnContext(t *testing.T) {
	ctx := &ctxdriver.Column{}
	column := columns.NewText[inlineSelectModel]("Status").
		TooltipFn(func(received *ctxdriver.Column) (string, error) {
			if received != ctx {
				t.Fatal("expected the resolved column context")
			}
			return "Dynamic tooltip", nil
		})

	if got := column.Resolve(ctx).GetTooltip(); got != "Dynamic tooltip" {
		t.Fatalf("expected dynamic tooltip, got %q", got)
	}
}
