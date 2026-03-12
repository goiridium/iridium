package menu

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	"github.com/iridiumgo/iridium/core/tools"
)

type MenuResolvable[Context context.CustomContext] struct {
	*traits.Actionable
	TitleStr    tools.Resolvable[Context, string]
	MenuActions []*MenuActionResolvable[Context]
	PositionStr tools.Resolvable[Context, MenuOffSet]
	OffsetPxStr tools.Resolvable[Context, int]
}

func NewMenuResolvable[Context context.CustomContext]() *MenuResolvable[Context] {
	return &MenuResolvable[Context]{
		Actionable:  traits.NewActionable(),
		MenuActions: make([]*MenuActionResolvable[Context], 0),
		PositionStr: tools.Resolvable[Context, MenuOffSet]{IsStatic: true, StaticValue: MenuOffSetBottom},
	}
}

func (rm *MenuResolvable[Context]) Title(title string) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.TitleStr, title)
	return rm
}

func (rm *MenuResolvable[Context]) TitleFn(fn func(ctx *ctxAction.Action) string) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.TitleStr, fn)
	return rm
}

func (rm *MenuResolvable[Context]) Actions(actions ...*MenuActionResolvable[Context]) *MenuResolvable[Context] {
	rm.MenuActions = actions
	for _, action := range actions {
		rm.Actionable.PrefixedSubActionable("menu", action.Actionable)
	}
	return rm
}

func (rm *MenuResolvable[Context]) Position(position MenuOffSet) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.PositionStr, position)
	return rm
}

func (rm *MenuResolvable[Context]) PositionFn(position func(ctx Context) MenuOffSet) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.PositionStr, position)
	return rm
}

func (rm *MenuResolvable[Context]) OffsetPx(offsetPx int) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.OffsetPxStr, offsetPx)
	return rm
}

func (rm *MenuResolvable[Context]) OffsetPxFn(offsetPx func(ctx Context) int) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.OffsetPxStr, offsetPx)
	return rm
}

func (rm *MenuResolvable[Context]) ResolveToComponent(ctx Context) templ.Component {
	return bootstrap.MustResolveComponentFromResolvableWithContext[*MenuResolvable[Context], *MenuConcrete, Context](
		ctx, resolvers.MenuResolver, views.LayoutMenu, rm,
	)
}

func (rm *MenuResolvable[Context]) ResolveToConcrete(ctx Context) *MenuConcrete {
	concreteMenuActions := make([]*MenuActionConcrete, 0)
	for _, action := range rm.MenuActions {
		concreteMenuActions = append(concreteMenuActions, action.Resolve(ctx))
	}

	return &MenuConcrete{
		Title:       rm.TitleStr.Get(ctx),
		MenuActions: concreteMenuActions,
		Position:    rm.PositionStr.Get(ctx),
		OffsetPx:    rm.OffsetPxStr.Get(ctx),
	}
}
