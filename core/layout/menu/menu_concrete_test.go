package menu

import (
	"testing"

	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks"
)

func TestGetMenuActionsNormalisesSeparatorsAroundVisibleActions(t *testing.T) {
	menuAction := func(hidden, top, bottom bool) *actions.MenuActionConcrete {
		return &actions.MenuActionConcrete{
			IActionConcrete: &actions.ActionConcrete{
				ButtonObj: &blocks.ButtonConcrete{HiddenBool: hidden},
			},
			TopSeparatorBool:    top,
			BottomSeparatorBool: bottom,
		}
	}

	menu := &MenuConcrete{MenuActions: []*actions.MenuActionConcrete{
		menuAction(true, false, false),
		menuAction(true, true, false),
		menuAction(false, true, true),
		menuAction(true, false, false),
		menuAction(false, true, true),
	}}

	resolved := menu.GetMenuActions()
	if len(resolved) != 2 {
		t.Fatalf("expected 2 visible actions, got %d", len(resolved))
	}
	if resolved[0].HasTopSeperator() {
		t.Fatal("leading separator should not render when the section above is empty")
	}
	if !resolved[0].HasBottomSeperator() {
		t.Fatal("expected separator between visible sections")
	}
	if resolved[1].HasTopSeperator() {
		t.Fatal("adjacent separators should collapse to one boundary")
	}
	if resolved[1].HasBottomSeperator() {
		t.Fatal("trailing separator should not render")
	}
}

func TestGetMenuActionsDoesNotMutateResolvedActions(t *testing.T) {
	action := &actions.MenuActionConcrete{
		IActionConcrete:  &actions.ActionConcrete{ButtonObj: &blocks.ButtonConcrete{}},
		TopSeparatorBool: true,
	}
	menu := &MenuConcrete{MenuActions: []*actions.MenuActionConcrete{action}}

	resolved := menu.GetMenuActions()
	if resolved[0].HasTopSeperator() {
		t.Fatal("single visible action should not render a leading separator")
	}
	if !action.TopSeparatorBool {
		t.Fatal("normalisation should not mutate the resolved action")
	}
}
