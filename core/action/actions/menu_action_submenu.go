package actions

import (
	"fmt"

	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/tools"
)

// submenuRoutes is the source a trigger's item routes are added under, so a
// later Submenu call replaces them.
const submenuRoutes = "menu/submenu"

// Submenu turns this action into a submenu trigger: the menu shows it with a
// chevron, and pointing at it, clicking it or pressing the right arrow on it
// opens a panel beside the menu with items in it. On a phone the panel
// replaces the menu, with a row to go back.
//
// A trigger runs nothing itself, so it can't also have a Callback, URL or
// ModalForm; giving it one panics. The items are ordinary menu actions: they
// group by GroupName as a menu's actions do, and an item can have a Submenu
// of its own. The trigger's Authorize, Hidden and Disabled cover every item: an
// item's route refuses a request its trigger refuses, and a trigger with no
// item shown is left out of the menu.
//
// Each item's route is nested under the trigger's, so two submenus can both
// have an item named "delete"; names must differ among one trigger's items.
// Calling Submenu again replaces the items.
func (mar *MenuActionResolvable[Context, T]) Submenu(items ...*MenuActionResolvable[Context, T]) *MenuActionResolvable[Context, T] {
	if mar.callbackRegistered || mar.Registerable != nil || hasURL(&mar.URLStr) {
		panic(fmt.Sprintf("menu action %q: a submenu trigger can't also have a Callback, URL or ModalForm", mar.GetName()))
	}
	seen := make(map[string]bool, len(items))
	children := make([]*MenuActionResolvable[Context, T], 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		if item == mar {
			panic(fmt.Sprintf("menu action %q can't be an item of its own submenu", mar.GetName()))
		}
		slug := item.GetSlug()
		if seen[slug] {
			panic(fmt.Sprintf("menu action %q: two items of its submenu are named %q", mar.GetName(), item.GetName()))
		}
		seen[slug] = true
		children = append(children, item)
	}
	if len(children) == 0 {
		panic(fmt.Sprintf("menu action %q: Submenu needs at least one item", mar.GetName()))
	}

	mar.setSubmenuItems(children)
	return mar
}

// setSubmenuItems makes children the items of the trigger's submenu: their
// routes nest under its route and answer to its Authorize, Hidden and
// Disabled.
func (mar *MenuActionResolvable[Context, T]) setSubmenuItems(children []*MenuActionResolvable[Context, T]) {
	mar.Actionable.RemoveSource(submenuRoutes)
	for _, child := range children {
		child.parentAccess = mar.access
		if mar.ModelDriver.Resolver != nil || mar.ModelDriver.IsStatic {
			child.SetDriver(mar.ModelDriver)
		}
		if mar.SlugResolver != nil {
			child.SetSlugResolver(mar.SlugResolver)
		}
		mar.Actionable.PrefixedSubActionableFrom(submenuRoutes, mar.registrationRoute(), child.Actionable)
	}
	mar.Children = children
}

// HasSubmenu reports whether the action is a submenu trigger.
func (mar *MenuActionResolvable[Context, T]) HasSubmenu() bool {
	return len(mar.Children) > 0
}

// SetDriver sets the driver the action, and every item of its submenu,
// loads its record with. Not for end user use.
func (mar *MenuActionResolvable[Context, T]) SetDriver(drFn driver.Resolvable[*ctxdriver.Resolve, T]) {
	mar.ActionResolvable.SetDriver(drFn)
	for _, child := range mar.Children {
		child.SetDriver(drFn)
	}
}

// refuseOnTrigger panics when an action that runs something is configured
// on a submenu trigger.
func (mar *MenuActionResolvable[Context, T]) refuseOnTrigger(method string) {
	if mar.HasSubmenu() {
		panic(fmt.Sprintf("menu action %q has a submenu, so it can't also have a %s", mar.GetName(), method))
	}
}

// hasURL reports whether URL or URLFn was set.
func hasURL[Context ctxbase.CustomContext](url *tools.Resolvable[Context, string]) bool {
	return url.Resolver != nil || (url.IsStatic && url.StaticValue != "")
}

func isHiddenMenuAction(action *MenuActionConcrete) bool {
	return action.GetButtonBlock() == nil || action.GetButtonBlock().IsHidden()
}
