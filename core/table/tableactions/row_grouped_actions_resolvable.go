package tableactions

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
)

type RowGroupedActionsResolvable[T core.Model] struct {
	Menu    menu.MenuResolvable[*ctxTable.TableRowAction[T], T]
	Trigger blocks.ButtonResolvable[*ctxTable.TableRowAction[T]]
	Driver  driver.IDriver[T]
}

func NewRowGroupedActionsResolvable[T core.Model]() *RowGroupedActionsResolvable[T] {
	RegisterGroupedRowActions[T]()
	actions.RegisterTableMenuAction[T]()
	trigger := *blocks.NewButtonResolvable[*ctxTable.TableRowAction[T]]("Actions")
	trigger.Icon(icons.EllipsisVertical).
		Label("").
		Style(config.ButtonStyleGhost)

	rgar := &RowGroupedActionsResolvable[T]{
		Menu:    *menu.NewMenuResolvable[*ctxTable.TableRowAction[T], T](),
		Trigger: trigger,
	}
	return rgar
}

// Setters

func (rgar *RowGroupedActionsResolvable[T]) MenuTitle(title string) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Menu.TitleStr, title)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) MenuTitleFn(title func(ctx *ctxTable.TableRowAction[T]) string) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Menu.TitleStr, title)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) MenuActions(acts ...*actions.MenuActionResolvable[*ctxTable.TableRowAction[T], T]) *RowGroupedActionsResolvable[T] {
	rgar.Menu.Actions(acts...)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) ShowGroupNames(on ...bool) *RowGroupedActionsResolvable[T] {
	rgar.Menu.ShowGroupNames(on...)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) ShowGroupNamesFn(fn func(ctx *ctxTable.TableRowAction[T]) bool) *RowGroupedActionsResolvable[T] {
	rgar.Menu.ShowGroupNamesFn(fn)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerLabel(text string) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.LabelStr, text)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerLabelFn(text func(ctx *ctxTable.TableRowAction[T]) string) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.LabelStr, text)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerIcon(icon *icon.Icon) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.IconObj, icon)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerIconFn(icon func(ctx *ctxTable.TableRowAction[T]) *icon.Icon) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.IconObj, icon)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerStyle(style config.ButtonStyle) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.StyleStr, style)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerStyleFn(style func(ctx *ctxTable.TableRowAction[T]) config.ButtonStyle) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.StyleStr, style)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerSize(size config.ButtonSize) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.SizeStr, size)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerSizeFn(size func(ctx *ctxTable.TableRowAction[T]) config.ButtonSize) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.SizeStr, size)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerDisabled(disabled bool) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.DisabledBool, disabled)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerDisabledFn(disabled func(ctx *ctxTable.TableRowAction[T]) bool) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.DisabledBool, disabled)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) Shortcut(shortcut string) *RowGroupedActionsResolvable[T] {
	s := shortcuts.NewShortcut(shortcut)
	tools.SetFieldValue(&rgar.Trigger.ShortcutObj, s)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) ShortcutFn(shortcut func(ctx *ctxTable.TableRowAction[T]) string) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.ShortcutObj, func(ctx *ctxTable.TableRowAction[T]) *shortcuts.Shortcut {
		str := shortcut(ctx)
		s := shortcuts.NewShortcut(str)
		return s
	})
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) HideShortcut(on ...bool) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.HideShortcutBool, len(on) == 0 || on[0])
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) HideShortcutFn(hideShortcut func(ctx *ctxTable.TableRowAction[T]) bool) *RowGroupedActionsResolvable[T] {
	tools.SetFieldValue(&rgar.Trigger.HideShortcutBool, hideShortcut)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) SetDriver(driver driver.IDriver[T]) *RowGroupedActionsResolvable[T] {
	rgar.Driver = driver
	return rgar
}

// Other

func (rgar *RowGroupedActionsResolvable[T]) Resolve(ctx *ctxTable.TableRowAction[T]) *RowGroupedActionsConcrete {
	return registry.MustResolveConcreteWithContext[*RowGroupedActionsResolvable[T], *RowGroupedActionsConcrete, *ctxTable.TableRowAction[T]](
		ctx, resolvers.GroupedActionResolver, rgar,
	)
}
