package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/blocks/config"
)

// A menu action's style and link were ignored: every item rendered as the
// same <button class="ir-menu-item">, so Destructive() looked like any other
// item and a link action was a button. The item now carries its style, and a
// link action is a link.
func TestMenuActionRendersItsStyleAndLink(t *testing.T) {
	render := func(button *blocks.ButtonConcrete) string {
		var rendered bytes.Buffer
		if err := NewMenuAction(button).Component().Render(context.Background(), &rendered); err != nil {
			t.Fatalf("render menu action: %v", err)
		}
		return rendered.String()
	}

	destructive := blocks.NewButton("Delete")
	destructive.StyleStr = config.ButtonStyleDestructive
	if out := render(destructive); !strings.Contains(out, `<button type="button" class="ir-menu-item" role="menuitem" name="" data-style="destructive"`) {
		t.Errorf("a destructive menu item doesn't say so: %s", out)
	}

	plain := blocks.NewButton("Edit")
	if out := render(plain); strings.Contains(out, "data-style") {
		t.Errorf("a primary menu item has a style: %s", out)
	}

	submit := blocks.NewButton("Send")
	submit.AttributesMap = map[string]any{"type": "submit", "form": "order"}
	if out := render(submit); strings.Count(out, "type=") != 1 || !strings.Contains(out, `type="submit"`) {
		t.Errorf("a menu item doesn't keep the type the app gives it: %s", out)
	}

	link := blocks.NewButton("Open")
	link.IsHTMLLinkBool = true
	link.AttributesMap = map[string]any{"href": "/orders/1"}
	if out := render(link); !strings.Contains(out, `<a class="ir-menu-item" role="menuitem"`) || !strings.Contains(out, `href="/orders/1"`) {
		t.Errorf("a link menu item isn't a link: %s", out)
	}
}
