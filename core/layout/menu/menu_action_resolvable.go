package menu

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type MenuActionResolvable[Context context.CustomContext] struct {
	*traits.Actionable
	actions.ActionRouting[Context]

	NameStr             util.Resolvable[Context, string]
	LabelStr            util.Resolvable[Context, string]
	IconObj             util.Resolvable[Context, *icon.Icon]
	ShortCutStr         util.Resolvable[Context, string]
	DisabledBool        util.Resolvable[Context, bool]
	AttributesMap       util.Resolvable[Context, map[string]any]
	TopSeparatorBool    util.Resolvable[Context, bool]
	BottomSeparatorBool util.Resolvable[Context, bool]
}

func NewResolvableMenuAction[Context context.CustomContext](name string) *MenuActionResolvable[Context] {
	return &MenuActionResolvable[Context]{
		ActionRouting: *actions.NewActionRouting[Context](name),
		Actionable:    traits.NewActionable(),
	}
}

// Embedded

func (mar *MenuActionResolvable[Context]) Callback(fn func(ctx Context)) *MenuActionResolvable[Context] {
	mar.CallbackFn = fn
	mar.Actionable.Register(
		"/header-actions/"+mar.GetName(),
		func(route string, mux wrapper.IMux) {
			mar.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*MenuActionResolvable[Context], Context](
				route,
				mar.CallbackFn,
				mar,
				mux,
			)
		},
	)
	return mar
}

func (mar *MenuActionResolvable[Context]) Label(label string) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context]) LabelFn(label func(ctx Context) string) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context]) Icon(icon *icon.Icon) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context]) IconFn(icon func(ctx Context) *icon.Icon) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context]) ShortCut(shortcut string) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.ShortCutStr, shortcut)
	return mar
}

func (mar *MenuActionResolvable[Context]) ShortCutFn(shortcut func(ctx Context) string) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.ShortCutStr, shortcut)
	return mar
}

func (mar *MenuActionResolvable[Context]) Disabled(disabled bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.DisabledBool, disabled)
	return mar
}

func (mar *MenuActionResolvable[Context]) DisabledFn(disabled func(ctx Context) bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.DisabledBool, disabled)
	return mar
}

func (mar *MenuActionResolvable[Context]) Attributes(attributes map[string]any) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.AttributesMap, attributes)
	return mar
}

func (mar *MenuActionResolvable[Context]) AttributesFn(attributes func(ctx Context) map[string]any) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.AttributesMap, attributes)
	return mar
}

func (mar *MenuActionResolvable[Context]) TopSeparator(topSeparator bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.TopSeparatorBool, topSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context]) TopSeparatorFn(topSeparator func(ctx Context) bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.TopSeparatorBool, topSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context]) BottomSeparator(bottomSeparator bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.BottomSeparatorBool, bottomSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context]) BottomSeparatorFn(bottomSeparator func(ctx Context) bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.BottomSeparatorBool, bottomSeparator)
	return mar
}

// Other

func (rma *MenuActionResolvable[Context]) Resolve(ctx Context) *MenuActionConcrete {

	att := attributes.ActionAttributes(rma.SlugStr, false, "", "", ctx.GetPanelPath())

	return &MenuActionConcrete{
		NameStr:         rma.NameStr.Get(ctx),
		LabelStr:        rma.LabelStr.Get(ctx),
		IconObj:         rma.IconObj.Get(ctx),
		ShortCutStr:     rma.ShortCutStr.Get(ctx),
		DisabledBool:    rma.DisabledBool.Get(ctx),
		AttributesMap:   att,
		TopSeparator:    rma.TopSeparatorBool.Get(ctx),
		BottomSeparator: rma.BottomSeparatorBool.Get(ctx),
	}
}
