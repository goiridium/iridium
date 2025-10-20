package menu

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type MenuActionResolvable[Context context.CustomContext] struct {
	*traits.Actionable
	actions.ActionResolvable[Context]
}

func NewResolvableMenuAction[Context context.CustomContext](name string) *MenuActionResolvable[Context] {
	return &MenuActionResolvable[Context]{
		ActionResolvable: *actions.NewActionResolvable[Context](name),
		Actionable:       traits.NewCarrier(),
	}
}

// Embedded

func (mar *MenuActionResolvable[Context]) Callback(fn func(ctx Context)) *MenuActionResolvable[Context] {
	mar.CallbackFn = fn
	mar.Actionable.Register(
		"/table/bulk-actions/"+mar.GetName(),
		func(route string) {
			mar.SlugStr = route
			bootstrap.RegisterAction[*MenuActionResolvable[Context], Context](
				route,
				mar.CallbackFn,
				mar,
			)
		},
	)
	return mar
}

func (mar *MenuActionResolvable[Context]) Label(label string) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.ActionResolvable.ButtonObj.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context]) LabelFn(label func(ctx Context) string) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.ActionResolvable.ButtonObj.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context]) Icon(icon *icon.Icon) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.ActionResolvable.ButtonObj.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context]) IconFn(icon func(ctx Context) *icon.Icon) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.ActionResolvable.ButtonObj.IconObj, icon)
	return mar
}

func (rma *MenuActionResolvable[Context]) Style(style config.ButtonStyle) *MenuActionResolvable[Context] {
	util.SetFieldValue(&rma.ActionResolvable.ButtonObj.StyleStr, style)
	return rma
}

func (rma *MenuActionResolvable[Context]) StyleFn(style func(ctx Context) config.ButtonStyle) *MenuActionResolvable[Context] {
	util.SetFieldValue(&rma.ActionResolvable.ButtonObj.StyleStr, style)
	return rma
}

// Other

func (rma *MenuActionResolvable[Context]) Resolve(ctx Context) *MenuActionConcrete {
	return &MenuActionConcrete{
		Action: *rma.ActionResolvable.Resolve(ctx),
	}
}
