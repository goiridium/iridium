package menu

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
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
	ctx := ctxAction.NewActionContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())
	menu := NewMenuResolvable[*ctxAction.Action, struct{}]().ShowGroupNames()

	if !menu.ShowGroupNamesBool.Get(ctx) {
		t.Fatal("expected group names to be visible")
	}

	menu.ShowGroupNamesFn(func(_ *ctxAction.Action) bool { return false })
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
