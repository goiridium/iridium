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
		if action.HasSubmenu() {
			menuActions = append(menuActions, submenuItem{action})
			continue
		}
		menuActions = append(menuActions, action)
	}
	return menuActions
}

func (mc *MenuConcrete) GetMenuGroups() []layout.IViewMenuGroup {
	return groupMenuActions(mc.MenuActions)
}

// groupMenuActions puts the shown actions into groups by group name, in the
// order each name first appears. A menu and every submenu in it group the
// same way.
func groupMenuActions(menuActions []*actions.MenuActionConcrete) []layout.IViewMenuGroup {
	groups := make([]*MenuGroupConcrete, 0)
	groupIndexes := make(map[string]int)

	for _, action := range menuActions {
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

// submenuItem shows a submenu trigger to the menu view: its button opens
// the panel of its items' groups.
type submenuItem struct {
	*actions.MenuActionConcrete
}

func (s submenuItem) HasSubmenu() bool {
	return true
}

func (s submenuItem) GetSubmenuTrigger() layout.IViewMenuButton {
	return s.GetButtonBlock()
}

func (s submenuItem) GetSubmenuGroups() []layout.IViewMenuGroup {
	return groupMenuActions(s.Children)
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
