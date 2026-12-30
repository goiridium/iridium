package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

type rolesProbeGroup struct {
	name  string
	items []IViewMenuAction
}

func (g rolesProbeGroup) GetName() string               { return g.name }
func (g rolesProbeGroup) GetActions() []IViewMenuAction { return g.items }

type rolesProbeItem string

func (i rolesProbeItem) Component() templ.Component {
	return templ.Raw(`<button class="ir-menu-item" role="menuitem">` + string(i) + `</button>`)
}

// A menu's trigger says it opens a menu, so the panel is one. A screen reader
// reads a menu's items and not the text between them, so a group whose name
// shows is named by it, and a separator is one.
func TestAMenuIsAMenuAndItsGroupsAreNamed(t *testing.T) {
	var rendered bytes.Buffer
	if err := NewMenu(anchorProbeMenu{}).UserMenuComponent().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render the menu: %v", err)
	}
	if !strings.Contains(rendered.String(), `class="ir-menu-panel" role="menu"`) {
		t.Errorf("the menu's panel is not a menu: %s", rendered.String())
	}

	groups := []IViewMenuGroup{
		rolesProbeGroup{name: "Status", items: []IViewMenuAction{rolesProbeItem("Draft")}},
		rolesProbeGroup{name: "Danger", items: []IViewMenuAction{rolesProbeItem("Delete")}},
	}
	rendered.Reset()
	if err := MenuItems(groups, true).Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render the items: %v", err)
	}
	html := rendered.String()
	for _, want := range []string{
		`<div role="group" aria-label="Status"><div class="ir-menu-group-title" aria-hidden="true">Status</div>`,
		`<div class="ir-menu-separator" role="separator"></div>`,
		`<div role="group" aria-label="Danger">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("want %s in: %s", want, html)
		}
	}
}
