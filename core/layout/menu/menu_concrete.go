package menu

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/view/components/layout"
)

type MenuConcrete struct {
	Title       string
	MenuActions []*MenuActionConcrete
	Position    MenuOffSet
	OffsetPx    int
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

func (mc *MenuConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Menu, mc)
}
