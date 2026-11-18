package menu

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/view/core/field/layout"
)

type MenuConcrete struct {
	Title          string
	MenuActions    []*actions.MenuActionConcrete
	Position       MenuOffset
	OffsetPx       int
	ShowGroupNames bool
	Avatar         string
	Label          string
	Description    string
	NoAvatar       bool
}

func (mc *MenuConcrete) GetTitle() string {
	return mc.Title
}

type MenuGroupConcrete struct {
	Name    string
	Actions []*actions.MenuActionConcrete
}

func (mg *MenuGroupConcrete) GetName() string {
	return mg.Name
}

func (mg *MenuGroupConcrete) GetActions() []layout.IViewMenuAction {
	menuActions := make([]layout.IViewMenuAction, 0, len(mg.Actions))
	for _, action := range mg.Actions {
		menuActions = append(menuActions, action)
	}
	return menuActions
}

func (mc *MenuConcrete) GetMenuGroups() []layout.IViewMenuGroup {
	groups := make([]*MenuGroupConcrete, 0)
	groupIndexes := make(map[string]int)

	for _, action := range mc.MenuActions {
		if action == nil || action.GetButtonBlock() == nil || action.GetButtonBlock().IsHidden() {
			continue
		}

		name := action.GetGroupName()
		index, exists := groupIndexes[name]
		if !exists {
			index = len(groups)
			groupIndexes[name] = index
			groups = append(groups, &MenuGroupConcrete{Name: name})
		}
		groups[index].Actions = append(groups[index].Actions, action)
	}

	menuGroups := make([]layout.IViewMenuGroup, 0, len(groups))
	for _, group := range groups {
		menuGroups = append(menuGroups, group)
	}
	return menuGroups
}

func (mc *MenuConcrete) ShouldShowGroupNames() bool {
	return mc.ShowGroupNames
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
	return registry.MustResolveTypedView(views.Menu, mc)
}
