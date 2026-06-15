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
	var actions []layout.IViewMenuAction
	for _, action := range mc.MenuActions {
		actions = append(actions, action)
	}
	return actions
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
