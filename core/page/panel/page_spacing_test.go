package panel

import (
	"testing"

	"github.com/iridiumgo/iridium/core/enum"
)

func TestPanelPageVerticalPaddingModes(t *testing.T) {
	compact := NewCustomPanelPage("Compact", "/compact").CompactVerticalPadding()
	if got := compact.VerticalPaddingStr.Get(nil); got != enum.PageVerticalPaddingCompact {
		t.Fatalf("compact vertical padding = %q", got)
	}

	none := NewCustomPanelPage("None", "/none").NoVerticalPadding()
	if got := none.VerticalPaddingStr.Get(nil); got != enum.PageVerticalPaddingNone {
		t.Fatalf("no vertical padding = %q", got)
	}
}
