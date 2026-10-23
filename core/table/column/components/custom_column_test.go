package components_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/table/column"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

func TestCustomColumnRendersFrameworkCellWithColumnKey(t *testing.T) {
	batch.RegisterTableViews[inlineSelectModel]()
	instance := &tableComponents.CustomColumnInstance[inlineSelectModel]{
		ColumnInstance: column.ColumnInstance[inlineSelectModel]{
			ColumnConcrete: column.ColumnConcrete[inlineSelectModel]{Key: "ScheduleStatus"},
		},
		CustomColumnCellConcrete: tableComponents.CustomColumnCellConcrete{
			TemplComponent: templ.Raw(`<span>Custom value</span>`),
		},
	}
	var rendered bytes.Buffer

	if err := instance.Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render custom column: %v", err)
	}
	html := rendered.String()
	if !strings.Contains(html, `<td data-col-key="ScheduleStatus"`) {
		t.Fatalf("expected framework-owned cell key, got %s", html)
	}
	if !strings.Contains(html, "Custom value") {
		t.Fatalf("expected custom component contents, got %s", html)
	}
}

func TestCustomColumnKeepsEmptyCellWhenComponentIsNil(t *testing.T) {
	batch.RegisterTableViews[inlineSelectModel]()
	instance := &tableComponents.CustomColumnInstance[inlineSelectModel]{
		ColumnInstance: column.ColumnInstance[inlineSelectModel]{
			ColumnConcrete: column.ColumnConcrete[inlineSelectModel]{Key: "Optional"},
		},
	}
	var rendered bytes.Buffer

	if err := instance.Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render empty custom column: %v", err)
	}
	if !strings.Contains(rendered.String(), `data-col-key="Optional"`) {
		t.Fatalf("expected empty custom cell to preserve its column, got %s", rendered.String())
	}
}
