package menu

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type ResolvableMenu struct {
	TitleStr    util.Resolvable[context.ActionContext, string]
	MenuActions []*ResolvableMenuAction
}

func NewResolvableMenu() *ResolvableMenu {
	return &ResolvableMenu{}
}

func (rm *ResolvableMenu) Resolve(ctx *context.ActionContext) *ConcreteMenu {
	concreteMenuActions := make([]*ConcreteMenuAction, 0)
	for _, action := range rm.MenuActions {
		concreteMenuActions = append(concreteMenuActions, action.Resolve(ctx))
	}

	return &ConcreteMenu{
		Title:       rm.TitleStr.Get(ctx),
		MenuActions: concreteMenuActions,
	}
}

func (rm *ResolvableMenu) Title(title string) *ResolvableMenu {
	util.SetFieldValue(&rm.TitleStr, title)
	return rm
}

func (rm *ResolvableMenu) TitleFn(fn func(ctx *context.ActionContext) string) *ResolvableMenu {
	util.SetFieldValue(&rm.TitleStr, fn)
	return rm
}

func (rm *ResolvableMenu) Actions(actions ...*ResolvableMenuAction) *ResolvableMenu {
	rm.MenuActions = actions
	return rm
}
