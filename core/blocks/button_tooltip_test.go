package blocks

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxAction"
)

func TestButtonTooltipResolves(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	ctx := ctxAction.NewActionContext(req, httptest.NewRecorder())

	button := NewButtonResolvable[*ctxAction.Action]("export").
		Tooltip("Export selected records")

	concrete := resolveButton(ctx, button)
	if got := concrete.GetTooltip(); got != "Export selected records" {
		t.Fatalf("expected tooltip to resolve, got %q", got)
	}
}

func TestButtonTooltipFnResolves(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	ctx := ctxAction.NewActionContext(req, httptest.NewRecorder())

	button := NewButtonResolvable[*ctxAction.Action]("export").
		TooltipFn(func(ctx *ctxAction.Action) string {
			return "Generated help"
		})

	concrete := resolveButton(ctx, button)
	if got := concrete.GetTooltip(); got != "Generated help" {
		t.Fatalf("expected tooltip callback to resolve, got %q", got)
	}
}

func TestButtonCopyPreservesTooltip(t *testing.T) {
	button := NewButtonResolvable[*ctxAction.Action]("export").
		Tooltip("Export selected records")

	copied := button.Copy()
	if got := copied.TooltipStr.StaticValue; got != "Export selected records" {
		t.Fatalf("expected copied tooltip to be preserved, got %q", got)
	}
}
