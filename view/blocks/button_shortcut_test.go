package blocks

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	coreblocks "github.com/iridiumgo/iridium/core/blocks"
)

// ShortcutFn is how a shortcut is given to some users only, and returns ""
// for the others; that still rendered an empty hint badge (and "Ctrl+" a
// badge for a shortcut that can never fire).
func TestButtonWithoutAShortcutKeyRendersNoHint(t *testing.T) {
	render := func(shortcut string) string {
		t.Helper()
		button := coreblocks.NewButton("export")
		button.ShortcutObj = shortcuts.NewShortcut(shortcut)
		var rendered bytes.Buffer
		if err := NewButton(button).Component().Render(context.Background(), &rendered); err != nil {
			t.Fatalf("render %q: %v", shortcut, err)
		}
		return rendered.String()
	}

	for _, shortcut := range []string{"", "Ctrl+"} {
		if markup := render(shortcut); strings.Contains(markup, "data-shortcut-hint") || strings.Contains(markup, "x-shortcut") {
			t.Errorf("shortcut %q rendered a hint or a binding: %s", shortcut, markup)
		}
	}
	if markup := render("Ctrl+K"); !strings.Contains(markup, "data-shortcut-hint") || !strings.Contains(markup, "x-shortcut") {
		t.Errorf("Ctrl+K rendered no hint or binding: %s", markup)
	}
}
