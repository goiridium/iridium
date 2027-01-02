package tableactions

import (
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type RowGroupedActionsResolvable[T core.Model] struct {
	Menu    menu.MenuResolvable[*ctxtable.TableRowAction[T], T]
	Trigger blocks.ButtonResolvable[*ctxtable.TableRowAction[T]]
	Driver  driver.IDriver[T]
}

func NewRowGroupedActions[T core.Model]() *RowGroupedActionsResolvable[T] {
	RegisterGroupedRowActions[T]()
	actions.RegisterTableMenuAction[T]()
	trigger := *blocks.NewButtonResolvable[*ctxtable.TableRowAction[T]]("Actions")
	trigger.Icon(icons.EllipsisVertical).
		Label("").
		Style(config.ButtonStyleGhost)

	rgar := &RowGroupedActionsResolvable[T]{
		Menu:    *menu.New[*ctxtable.TableRowAction[T], T](),
		Trigger: trigger,
	}
	return rgar
}

// Setters

func (rgar *RowGroupedActionsResolvable[T]) MenuTitle(title string) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Menu.TitleStr, title)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) MenuTitleFn(title func(ctx *ctxtable.TableRowAction[T]) (string, error)) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Menu.TitleStr, title)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) MenuActions(acts ...*actions.MenuActionResolvable[*ctxtable.TableRowAction[T], T]) *RowGroupedActionsResolvable[T] {
	rgar.Menu.Actions(acts...)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) ShowGroupNames(on ...bool) *RowGroupedActionsResolvable[T] {
	rgar.Menu.ShowGroupNames(on...)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) ShowGroupNamesFn(fn func(ctx *ctxtable.TableRowAction[T]) (bool, error)) *RowGroupedActionsResolvable[T] {
	rgar.Menu.ShowGroupNamesFn(fn)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerLabel(text string) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.LabelStr, text)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerLabelFn(text func(ctx *ctxtable.TableRowAction[T]) (string, error)) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.LabelStr, text)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerIcon(icon *icon.Icon) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.IconObj, icon)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerIconFn(icon func(ctx *ctxtable.TableRowAction[T]) (*icon.Icon, error)) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.IconObj, icon)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerStyle(style config.ButtonStyle) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.StyleStr, style)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerStyleFn(style func(ctx *ctxtable.TableRowAction[T]) (config.ButtonStyle, error)) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.StyleStr, style)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerSize(size config.ButtonSize) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.SizeStr, size)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerSizeFn(size func(ctx *ctxtable.TableRowAction[T]) (config.ButtonSize, error)) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.SizeStr, size)
	return rgar
}

// TriggerDisabled greys out the button that opens the menu. Nothing opens the
// menu then, a right-click (RightClickContextMenu) included, and the routes of
// its actions refuse the request with 403, as a Disabled action's do.
func (rgar *RowGroupedActionsResolvable[T]) TriggerDisabled(disabled bool) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.DisabledBool, disabled)
	return rgar
}

// TriggerDisabledFn is TriggerDisabled for each row. It is checked on every
// request to the routes of the menu's actions as well as when the row renders.
func (rgar *RowGroupedActionsResolvable[T]) TriggerDisabledFn(disabled func(ctx *ctxtable.TableRowAction[T]) (bool, error)) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.DisabledBool, disabled)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) Shortcut(shortcut string) *RowGroupedActionsResolvable[T] {
	s := shortcuts.NewShortcut(shortcut)
	tools.SetFieldValue(&rgar.Trigger.ShortcutObj, s)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) ShortcutFn(shortcut func(ctx *ctxtable.TableRowAction[T]) (string, error)) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.ShortcutObj, tools.MapFn(shortcut, shortcuts.NewShortcut))
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) HideShortcut(on ...bool) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.HideShortcutBool, len(on) == 0 || on[0])
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) HideShortcutFn(hideShortcut func(ctx *ctxtable.TableRowAction[T]) (bool, error)) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.HideShortcutBool, hideShortcut)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) SetDriver(driver driver.IDriver[T]) *RowGroupedActionsResolvable[T] {
	rgar.Driver = driver
	return rgar
}

// Other

func (rgar *RowGroupedActionsResolvable[T]) Resolve(ctx *ctxtable.TableRowAction[T]) *RowGroupedActionsConcrete {
	return registry.MustResolveConcreteWithContext[*RowGroupedActionsResolvable[T], *RowGroupedActionsConcrete, *ctxtable.TableRowAction[T]](
		ctx, resolvers.GroupedActionResolver, rgar,
	)
}
