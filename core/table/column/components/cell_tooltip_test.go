package components_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

func TestCellTooltipFnResolvesForEachCell(t *testing.T) {
	model := inlineSelectModel{ID: 7, Status: "delayed"}
	column := tableComponents.NewTextColumnResolvable[inlineSelectModel, slicedriver.ArraySearchQuery[inlineSelectModel], slicedriver.ArraySortQuery[inlineSelectModel]]("Status").
		CellTooltipFn(func(ctx *ctxDriver.TableCell[inlineSelectModel]) string {
			return ctx.Model.Status + ": " + ctx.Value
		}).
		Sortable()
	concrete := column.Resolve(&ctxDriver.Column{})

	instance := concrete.Resolve(&ctxDriver.TableCell[inlineSelectModel]{
		Model: &model,
		Value: "Delayed until 14:00",
	})

	if instance.(*tableComponents.TextColumnInstance[inlineSelectModel]).CellTooltipStr != "delayed: Delayed until 14:00" {
		t.Fatalf("expected the cell tooltip callback to receive row context")
	}
}

func TestCellTooltipRendersTeleportedAndEscaped(t *testing.T) {
	batch.RegisterUserType[inlineSelectModel]()
	column := tableComponents.NewTextColumnResolvable[inlineSelectModel, slicedriver.ArraySearchQuery[inlineSelectModel], slicedriver.ArraySortQuery[inlineSelectModel]]("Status").
		CellTooltip(`<script>alert("unsafe")</script>`)
	concrete := column.Resolve(&ctxDriver.Column{})
	instance := concrete.Resolve(&ctxDriver.TableCell[inlineSelectModel]{Value: "Delayed"})
	var rendered bytes.Buffer

	if err := instance.Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render cell tooltip: %v", err)
	}

	html := rendered.String()
	if !strings.Contains(html, `class="ir-table-cell-tooltip"`) || !strings.Contains(html, `x-teleport="body"`) {
		t.Fatalf("expected a teleported cell tooltip, got %s", html)
	}
	if strings.Contains(html, `<script>`) || !strings.Contains(html, `&lt;script&gt;`) {
		t.Fatalf("expected tooltip text to be escaped, got %s", html)
	}
}

func TestEmptyCellTooltipDoesNotRenderTooltipMarkup(t *testing.T) {
	batch.RegisterUserType[inlineSelectModel]()
	column := tableComponents.NewTextColumnResolvable[inlineSelectModel, slicedriver.ArraySearchQuery[inlineSelectModel], slicedriver.ArraySortQuery[inlineSelectModel]]("Status").
		CellTooltipFn(func(_ *ctxDriver.TableCell[inlineSelectModel]) string { return "" })
	instance := column.Resolve(&ctxDriver.Column{}).Resolve(&ctxDriver.TableCell[inlineSelectModel]{Value: "Ready"})
	var rendered bytes.Buffer

	if err := instance.Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render cell without tooltip: %v", err)
	}
	if strings.Contains(rendered.String(), "global_tooltip") {
		t.Fatalf("expected empty tooltip text to omit tooltip markup, got %s", rendered.String())
	}
}
