package columns_test

import (
	"bytes"
	"context"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column/columns"
)

func TestCellTooltipFnResolvesForEachCell(t *testing.T) {
	model := inlineSelectModel{ID: 7, Status: "delayed"}
	column := columns.NewText[inlineSelectModel]("Status").
		CellTooltipFn(func(ctx *ctxdriver.TableCell[inlineSelectModel]) (string, error) {
			return ctx.Model.Status + ": " + ctx.Value, nil
		}).
		Sortable()
	concrete := column.Resolve(&ctxdriver.Column{})

	instance := concrete.Resolve(&ctxdriver.TableCell[inlineSelectModel]{
		Model: &model,
		Value: "Delayed until 14:00",
	})

	if instance.(*columns.TextColumnInstance[inlineSelectModel]).CellTooltipStr != "delayed: Delayed until 14:00" {
		t.Fatalf("expected the cell tooltip callback to receive row context")
	}
}

func TestCellTooltipRendersTeleportedAndEscaped(t *testing.T) {
	defaults.RegisterDefaultViews()
	column := columns.NewText[inlineSelectModel]("Status").
		CellTooltip(`<script>alert("unsafe")</script>`)
	concrete := column.Resolve(&ctxdriver.Column{})
	instance := concrete.Resolve(&ctxdriver.TableCell[inlineSelectModel]{Value: "Delayed"})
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
	column := columns.NewText[inlineSelectModel]("Status").
		CellTooltipFn(func(_ *ctxdriver.TableCell[inlineSelectModel]) (string, error) { return "", nil })
	instance := column.Resolve(&ctxdriver.Column{}).Resolve(&ctxdriver.TableCell[inlineSelectModel]{Value: "Ready"})
	var rendered bytes.Buffer

	if err := instance.Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render cell without tooltip: %v", err)
	}
	if strings.Contains(rendered.String(), "global_tooltip") {
		t.Fatalf("expected empty tooltip text to omit tooltip markup, got %s", rendered.String())
	}
}
