package columns

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/column/columns"
)

// An icon is all its cell shows, and its tooltip, which says what it means,
// opens for a pointer only: a screen reader said "image" and no more.
func TestAnIconColumnsIconIsNamedByItsTooltip(t *testing.T) {
	render := func(shown *icon.Icon, tooltip string, attributes templ.Attributes) string {
		t.Helper()
		var rendered bytes.Buffer
		err := NewIconColumn(&columns.IconCell{
			Cell:                   column.Cell{CellTooltipStr: tooltip, ComponentAttributeMap: attributes},
			IconColumnCellConcrete: columns.IconColumnCellConcrete{IconObj: shown},
		}).Component().Render(context.Background(), &rendered)
		if err != nil {
			t.Fatal(err)
		}
		_, svg, _ := strings.Cut(rendered.String(), "<svg")
		svg, _, _ = strings.Cut(svg, ">")
		return svg
	}

	if svg := render(icons.Check, "Paid", nil); !strings.Contains(svg, `aria-label="Paid"`) || !strings.Contains(svg, `role="img"`) {
		t.Errorf("the icon is not an image named by its tooltip: %s", svg)
	}
	if svg := render(icons.Check, "Paid", templ.Attributes{"aria-label": "Settled"}); !strings.Contains(svg, `aria-label="Settled"`) || strings.Contains(svg, "Paid") {
		t.Errorf("the icon lost the name the app gave it: %s", svg)
	}
	if svg := render(icons.Check, "", nil); strings.Contains(svg, "aria-label") {
		t.Errorf("an icon nobody explained has a name: %s", svg)
	}
}
