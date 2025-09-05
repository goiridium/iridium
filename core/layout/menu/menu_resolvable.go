package menu

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type MenuResolvable struct {
	TitleStr    util.Resolvable[context.ActionContext, string]
	MenuActions []*MenuActionResolvable
}

func NewMenuResolvable() *MenuResolvable {
	return &MenuResolvable{}
}

func (rm *MenuResolvable) ResolveToConcrete(ctx *context.ActionContext) *MenuConcrete {
	concreteMenuActions := make([]*MenuActionConcrete, 0)
	for _, action := range rm.MenuActions {
		concreteMenuActions = append(concreteMenuActions, action.Resolve(ctx))
	}

	return &MenuConcrete{
		Title:       rm.TitleStr.Get(ctx),
		MenuActions: concreteMenuActions,
	}
}

func (rm *MenuResolvable) Title(title string) *MenuResolvable {
	util.SetFieldValue(&rm.TitleStr, title)
	return rm
}

func (rm *MenuResolvable) TitleFn(fn func(ctx *context.ActionContext) string) *MenuResolvable {
	util.SetFieldValue(&rm.TitleStr, fn)
	return rm
}

func (rm *MenuResolvable) Actions(actions ...*MenuActionResolvable) *MenuResolvable {
	rm.MenuActions = actions
	return rm
}

func (rm *MenuResolvable) ResolveToComponent(w http.ResponseWriter, r *http.Request) templ.Component {
	return bootstrap.ResolveToComponentSafe[*MenuResolvable](w, r, resolvers.MenuResolver, views.LayoutMenu, rm)
}
