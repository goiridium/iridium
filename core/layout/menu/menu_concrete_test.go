package menu

import (
	"bytes"
	"context"
	"html"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/view/core/field/layout"
)

func TestGetMenuGroupsOmitsHiddenAndEmptyGroups(t *testing.T) {
	menuAction := func(group string, hidden bool) *actions.MenuActionConcrete {
		return &actions.MenuActionConcrete{
			IActionConcrete: &actions.ActionConcrete{
				ButtonObj: &blocks.ButtonConcrete{HiddenBool: hidden},
			},
			GroupNameStr: group,
		}
	}

	menu := &MenuConcrete{MenuActions: []*actions.MenuActionConcrete{
		menuAction("Hidden", true),
		menuAction("Manage", false),
		menuAction("Danger", false),
		menuAction("Manage", false),
	}}

	groups := menu.GetMenuGroups()
	if len(groups) != 2 {
		t.Fatalf("expected 2 non-empty groups, got %d", len(groups))
	}
	if groups[0].GetName() != "Manage" || len(groups[0].GetActions()) != 2 {
		t.Fatalf("expected Manage group with 2 actions, got %q with %d", groups[0].GetName(), len(groups[0].GetActions()))
	}
	if groups[1].GetName() != "Danger" || len(groups[1].GetActions()) != 1 {
		t.Fatalf("expected Danger group with 1 action, got %q with %d", groups[1].GetName(), len(groups[1].GetActions()))
	}
}

func TestShowGroupNamesSupportsStaticAndCallbackValues(t *testing.T) {
	ctx := ctxaction.NewActionContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())
	menu := New[*ctxaction.Action, struct{}]().ShowGroupNames()

	if !menu.ShowGroupNamesBool.Get(ctx) {
		t.Fatal("expected group names to be visible")
	}

	menu.ShowGroupNamesFn(func(_ *ctxaction.Action) (bool, error) { return false, nil })
	if menu.ShowGroupNamesBool.Get(ctx) {
		t.Fatal("expected callback to hide group names")
	}
}

func TestGetMenuGroupsKeepsUngroupedActionsTogether(t *testing.T) {
	menu := &MenuConcrete{MenuActions: []*actions.MenuActionConcrete{
		{IActionConcrete: &actions.ActionConcrete{ButtonObj: &blocks.ButtonConcrete{}}},
		{IActionConcrete: &actions.ActionConcrete{ButtonObj: &blocks.ButtonConcrete{}}},
	}}

	groups := menu.GetMenuGroups()
	if len(groups) != 1 || groups[0].GetName() != "" || len(groups[0].GetActions()) != 2 {
		t.Fatalf("expected one unnamed group containing both actions")
	}
}

// A menu's items are in the page only while it is open, so their shortcuts
// did nothing with the menu shut: its trigger answers for them.
func TestMenuTriggerAnswersForItsItemsShortcuts(t *testing.T) {
	item := func(shortcut string, change func(*blocks.ButtonConcrete), children ...*actions.MenuActionConcrete) *actions.MenuActionConcrete {
		button := blocks.NewButton("item")
		if shortcut != "" {
			button.ShortcutObj = shortcuts.NewShortcut(shortcut)
		}
		if change != nil {
			change(button)
		}
		return &actions.MenuActionConcrete{
			IActionConcrete: &actions.ActionConcrete{ButtonObj: button},
			Children:        children,
		}
	}
	hidden := func(b *blocks.ButtonConcrete) { b.HiddenBool = true }
	disabled := func(b *blocks.ButtonConcrete) { b.DisabledBool = true }

	for _, c := range []struct {
		name  string
		items []*actions.MenuActionConcrete
		want  string
	}{
		{"no shortcut", []*actions.MenuActionConcrete{item("", nil), item("Ctrl+", nil)}, ""},
		{"a shortcut", []*actions.MenuActionConcrete{item("", nil), item("D", nil)}, `[{"key":"D"}]`},
		{
			"its modifiers",
			[]*actions.MenuActionConcrete{item("Cmd+Shift+P", nil), item("Ctrl+Alt+Win+Space", nil)},
			`[{"key":"P","primary":true,"shift":true},{"key":"SPACE","meta":true,"ctrl":true,"alt":true}]`,
		},
		{
			"items that can't run",
			[]*actions.MenuActionConcrete{item("H", hidden), item("X", disabled), item("Z", disabled, item("Y", nil))},
			"",
		},
		{
			"items of a submenu",
			[]*actions.MenuActionConcrete{item("", nil, item("A", nil), item("", nil, item("B", nil)))},
			`[{"key":"A"},{"key":"B"}]`,
		},
		{
			"an item with a submenu",
			[]*actions.MenuActionConcrete{item("S", nil, item("A", nil))},
			`[{"key":"S"},{"key":"A"}]`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			var rendered bytes.Buffer
			menu := &MenuConcrete{Label: "Ada", MenuActions: c.items}
			if err := layout.NewMenu(menu).UserMenuComponent().Render(context.Background(), &rendered); err != nil {
				t.Fatalf("render: %v", err)
			}
			// The trigger, without the menu it opens.
			trigger, _, _ := strings.Cut(html.UnescapeString(rendered.String()), "<template")
			if c.want == "" {
				if strings.Contains(trigger, "shortcut") {
					t.Errorf("the trigger answers a shortcut: %s", trigger)
				}
				return
			}
			for _, want := range []string{`x-shortcut="runItemShortcut"`, `data-shortcuts="` + c.want + `"`} {
				if !strings.Contains(trigger, want) {
					t.Errorf("no %s in %s", want, trigger)
				}
			}
		})
	}
}
