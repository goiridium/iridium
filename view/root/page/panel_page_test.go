package page

import (
	"strings"
	"testing"
)

func TestWidgetsContainerClassKeepsSharedSpacingForGridLayouts(t *testing.T) {
	classes := strings.Fields(widgetsContainerClass(map[string]int{"lg": 2}))
	want := map[string]bool{
		"ir-panel-page-widgets":      false,
		"ir-panel-page-widgets-grid": false,
		"grid":                       false,
		"gap-4":                      false,
	}

	for _, class := range classes {
		if _, ok := want[class]; ok {
			want[class] = true
		}
	}

	for class, found := range want {
		if !found {
			t.Errorf("expected widget grid class %q in %q", class, classes)
		}
	}
}
