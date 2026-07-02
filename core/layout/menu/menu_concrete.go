package menu

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/view/core/field/layout"
)

type MenuConcrete struct {
	Title       string
	MenuActions []*actions.MenuActionConcrete
	Position    MenuOffSet
	OffsetPx    int
	Avatar      string
	Label       string
	Description string
	NoAvatar    bool
}

func (mc *MenuConcrete) GetTitle() string {
	return mc.Title
}

func (mc *MenuConcrete) GetMenuActions() []layout.IViewMenuAction {
	visible := make([]*actions.MenuActionConcrete, 0, len(mc.MenuActions))
	for _, action := range mc.MenuActions {
		if action == nil || action.GetButtonBlock() == nil || action.GetButtonBlock().IsHidden() {
			continue
		}

		// Separators are presentation state, so normalise a copy without
		// changing the resolved action shared by other menu presentations.
		copied := *action
		visible = append(visible, &copied)
	}

	for index, action := range visible {
		action.TopSeparatorBool = action.TopSeparatorBool && index > 0
		action.BottomSeparatorBool = action.BottomSeparatorBool && index < len(visible)-1

		// Adjacent bottom and top separators represent the same boundary.
		if index > 0 && visible[index-1].BottomSeparatorBool {
			action.TopSeparatorBool = false
		}
	}

	menuActions := make([]layout.IViewMenuAction, 0, len(visible))
	for _, action := range visible {
		menuActions = append(menuActions, action)
	}
	return menuActions
}

func (mc *MenuConcrete) GetPosition() string {
	return mc.Position.String()
}

func (mc *MenuConcrete) GetOffsetPx() int {
	return mc.OffsetPx
}

func (mc *MenuConcrete) GetAvatar() string {
	return mc.Avatar
}

func (mc *MenuConcrete) GetLabel() string {
	return mc.Label
}

func (mc *MenuConcrete) GetDescription() string {
	return mc.Description
}

func (mc *MenuConcrete) ShouldHideAvatar() bool {
	return mc.NoAvatar
}

func (mc *MenuConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Menu, mc)
}
