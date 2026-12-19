package blocks

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	coreblocks "github.com/goiridium/iridium/core/blocks"
)

func TestTooltipTimingAndPlacement(t *testing.T) {
	tests := []struct {
		name      string
		component templ.Component
		want      []string
		dontWant  []string
	}{
		{
			name:      "ordinary tooltip keeps the standard delay",
			component: Tooltip("Helpful text"),
			want:      []string{`data-tooltip-delay="500"`, `x-anchor.top.shift.offset.8`},
		},
		{
			name:      "field tooltip opens immediately",
			component: FieldTooltip("Field help"),
			want:      []string{`data-tooltip-delay="0"`, `x-anchor.top.shift.offset.8`},
		},
		{
			// The info icon was a plain span: keyboard users couldn't reach
			// it and screen readers never got its text.
			name:      "field tooltip icon can be focused and names its text",
			component: FieldTooltip("Field help"),
			want:      []string{`tabindex="0" role="img" aria-label="Field help"`, `role="tooltip"`},
		},
		{
			// A menu item's tooltip was placed inside the menu, which
			// scrolls, so the menu cut it off and the window's edge too.
			name:      "a menu item's tooltip is fixed in place and sized to the window",
			component: MenuTooltipTarget("Menu help", "menu-tooltip"),
			want:      []string{`x-if="rendered"`, `x-anchor.fixed.top.shift.offset.8`, `:style="tooltipStyle()"`},
		},
		{
			// The pointer passes through every other tooltip.
			name:      "an info tooltip is one the pointer can rest on",
			component: FieldTooltip("Field help"),
			want:      []string{`data-tooltip-hoverable="true"`},
		},
		{
			name:      "a menu item's tooltip lets the pointer through",
			component: MenuTooltipTarget("Menu help", "menu-tooltip"),
			dontWant:  []string{`data-tooltip-hoverable`},
		},
		{
			// Fixed, a tooltip inside a table opens away from its trigger.
			name:      "a tooltip beside its trigger in the page isn't fixed",
			component: TooltipTarget("Filter help", "filter-tooltip"),
			want:      []string{`x-anchor.top.shift.offset.8`},
			dontWant:  []string{`x-anchor.fixed`},
		},
		{
			name:      "mini-sidebar tooltip opens immediately on the right",
			component: NavigationTooltipTarget("Navigation help", "navigation-tooltip"),
			want:      []string{`data-tooltip-delay="0"`, `data-tooltip-mini-only="true"`, `x-anchor.right.offset.8`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output strings.Builder
			if err := tt.component.Render(context.Background(), &output); err != nil {
				t.Fatalf("render tooltip: %v", err)
			}

			for _, want := range tt.want {
				if !strings.Contains(output.String(), want) {
					t.Errorf("expected rendered tooltip to contain %q, got %s", want, output.String())
				}
			}
			for _, dontWant := range tt.dontWant {
				if strings.Contains(output.String(), dontWant) {
					t.Errorf("expected rendered tooltip not to contain %q, got %s", dontWant, output.String())
				}
			}
		})
	}
}

// A button's tooltip rendered inside the button, so in a table it sat in the
// row and the table's sticky header covered it on the first row; a container
// that hides its overflow cut it off too. It opens in <body>, as a table
// cell's tooltip does.
func TestAButtonsTooltipOpensInTheBody(t *testing.T) {
	button := coreblocks.NewButton("Inspect")
	button.TooltipStr = "Inspect this city"
	var rendered strings.Builder
	if err := NewButton(button).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render: %v", err)
	}
	markup := rendered.String()
	teleport := strings.Index(markup, `x-teleport="body"`)
	tooltip := strings.Index(markup, "Inspect this city")
	if teleport < 0 || tooltip < teleport {
		t.Fatalf("the button's tooltip isn't teleported to <body>: %s", markup)
	}
}

// A field's tooltip rendered inside its label. In a modal, which scrolls, long
// help text was cut off at the dialog's edge and gave it scrollbars. It opens
// in <body>, and stays open while the pointer is over it.
func TestAFieldsTooltipOpensInTheBody(t *testing.T) {
	var rendered strings.Builder
	if err := FieldTooltip("Field help").Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render: %v", err)
	}
	markup := rendered.String()
	teleport := strings.Index(markup, `x-teleport="body"`)
	tooltip := strings.Index(markup, `role="tooltip"`)
	if teleport < 0 || tooltip < teleport {
		t.Fatalf("the field's tooltip isn't teleported to <body>: %s", markup)
	}
	for _, want := range []string{`data-tooltip-info="true"`, `@mouseenter="keepOpen"`, `@mouseleave="leave"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("expected %q in %s", want, markup)
		}
	}
}

// A tooltip opened in <body> was hidden with display: none, so it was first
// placed at no size and showed in the wrong spot; on a phone, overflowing the
// screen there zoomed the page out. It stays laid out and fades with its state.
func TestATeleportedTooltipIsPlacedWhileLaidOut(t *testing.T) {
	for name, component := range map[string]templ.Component{
		"field":  FieldTooltip("Field help"),
		"button": TeleportedTooltipContent("Button help"),
	} {
		t.Run(name, func(t *testing.T) {
			var rendered strings.Builder
			if err := component.Render(context.Background(), &rendered); err != nil {
				t.Fatalf("render: %v", err)
			}
			markup := rendered.String()
			if strings.Contains(markup, `x-show="open"`) {
				t.Errorf("the tooltip is still hidden with display: none: %s", markup)
			}
			if !strings.Contains(markup, `data-state="closed" :data-state="open ? 'open' : 'closed'"`) {
				t.Errorf("the tooltip doesn't fade with its state: %s", markup)
			}
		})
	}
}
