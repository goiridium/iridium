package menu

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type MenuResolvable[Context context.CustomContext] struct {
	TitleStr    util.Resolvable[Context, string]
	MenuActions []*MenuActionResolvable[Context]
}

func NewMenuResolvable[Context context.CustomContext]() *MenuResolvable[Context] {
	return &MenuResolvable[Context]{}
}

func (rm *MenuResolvable[Context]) ResolveToConcrete(ctx Context) *MenuConcrete {
	concreteMenuActions := make([]*MenuActionConcrete, 0)
	for _, action := range rm.MenuActions {
		concreteMenuActions = append(concreteMenuActions, action.Resolve(ctx))
	}

	return &MenuConcrete{
		Title:       rm.TitleStr.Get(ctx),
		MenuActions: concreteMenuActions,
	}
}

func (rm *MenuResolvable[Context]) Title(title string) *MenuResolvable[Context] {
	util.SetFieldValue(&rm.TitleStr, title)
	return rm
}

func (rm *MenuResolvable[Context]) TitleFn(fn func(ctx *context.ActionContext) string) *MenuResolvable[Context] {
	util.SetFieldValue(&rm.TitleStr, fn)
	return rm
}

func (rm *MenuResolvable[Context]) Actions(actions ...*MenuActionResolvable[Context]) *MenuResolvable[Context] {
	rm.MenuActions = actions
	return rm
}

func (rm *MenuResolvable[Context]) ResolveToComponent(ctx Context) templ.Component {
	return bootstrap.MustResolveComponentFromResolvableWithContext[*MenuResolvable[Context], *MenuConcrete, Context](
		ctx, resolvers.MenuResolver, views.LayoutMenu, rm,
	)
}
