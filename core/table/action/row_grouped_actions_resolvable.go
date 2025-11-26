package action

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/util"
)

type RowGroupedActionsResolvable[T core.Model] struct {
	Menu    menu.MenuResolvable[*context.TableRowActionContext[T]]
	Trigger blocks.ButtonResolvable[*context.TableRowActionContext[T]]
	Driver  driver.IDriver[T]
}

func NewRowGroupedActionsResolvable[T core.Model]() *RowGroupedActionsResolvable[T] {
	trigger := *blocks.NewButtonResolvable[*context.TableRowActionContext[T]]("Actions")
	trigger.Icon(icons.EllipsisVertical).
		Label("").
		Style(config.ButtonStyleGhost)

	rgar := &RowGroupedActionsResolvable[T]{
		Menu:    *menu.NewMenuResolvable[*context.TableRowActionContext[T]](),
		Trigger: trigger,
	}
	return rgar
}

// Setters

func (rgar *RowGroupedActionsResolvable[T]) MenuTitle(title string) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Menu.TitleStr, title)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) MenuTitleFn(title func(ctx *context.TableRowActionContext[T]) string) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Menu.TitleStr, title)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) MenuActions(acts ...*menu.MenuActionResolvable[*context.TableRowActionContext[T]]) *RowGroupedActionsResolvable[T] {
	rgar.Menu.Actions(acts...)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerLabel(text string) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.LabelStr, text)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerLabelFn(text func(ctx *context.TableRowActionContext[T]) string) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.LabelStr, text)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerIcon(icon *icon.Icon) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.IconObj, icon)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerIconFn(icon func(ctx *context.TableRowActionContext[T]) *icon.Icon) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.IconObj, icon)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerStyle(style config.ButtonStyle) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.StyleStr, style)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerStyleFn(style func(ctx *context.TableRowActionContext[T]) config.ButtonStyle) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.StyleStr, style)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerSize(size config.ButtonSize) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.SizeStr, size)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerSizeFn(size func(ctx *context.TableRowActionContext[T]) config.ButtonSize) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.SizeStr, size)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerDisabled(disabled bool) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.DisabledBool, disabled)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) TriggerDisabledFn(disabled func(ctx *context.TableRowActionContext[T]) bool) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.DisabledBool, disabled)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) Shortcut(shortcut string) *RowGroupedActionsResolvable[T] {
	s := shortcuts.NewShortcut(shortcut)
	util.SetFieldValue(&rgar.Trigger.ShortcutObj, s)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) ShortcutFn(shortcut func(ctx *context.TableRowActionContext[T]) string) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.ShortcutObj, func(ctx *context.TableRowActionContext[T]) *shortcuts.Shortcut {
		str := shortcut(ctx)
		s := shortcuts.NewShortcut(str)
		return s
	})
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) HideShortcut() *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.HideShortCutBool, true)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) HideShortcutFn(hideShortcut func(ctx *context.TableRowActionContext[T]) bool) *RowGroupedActionsResolvable[T] {
	util.SetFieldValue(&rgar.Trigger.HideShortCutBool, hideShortcut)
	return rgar
}

func (rgar *RowGroupedActionsResolvable[T]) SetDriver(driver driver.IDriver[T]) *RowGroupedActionsResolvable[T] {
	rgar.Driver = driver
	return rgar
}

// Other

func (rgar *RowGroupedActionsResolvable[T]) Resolve(ctx *context.TableRowActionContext[T]) *RowGroupedActionsConcrete {
	return bootstrap.MustResolveConcreteWithContext[*RowGroupedActionsResolvable[T], *RowGroupedActionsConcrete, *context.TableRowActionContext[T]](
		ctx, resolvers.GroupedActionResolver, rgar,
	)
}
