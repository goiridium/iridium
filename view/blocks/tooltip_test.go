package blocks

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestTooltipTimingAndPlacement(t *testing.T) {
	tests := []struct {
		name      string
		component templ.Component
		want      []string
	}{
		{
			name:      "ordinary tooltip keeps the standard delay",
			component: Tooltip("Helpful text"),
			want:      []string{`data-tooltip-delay="500"`, `x-anchor.bottom-center.offset.8`},
		},
		{
			name:      "field tooltip opens immediately",
			component: FieldTooltip("Field help"),
			want:      []string{`data-tooltip-delay="0"`, `x-anchor.bottom-center.offset.8`},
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
		})
	}
}
