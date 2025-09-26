package menu

import (
	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/context"
)

type MenuActionResolvable[Context context.CustomContext] struct {
	Action     action.ActionResolvable[Context]
	SubActions []action.ActionResolvable[Context]
}

func (rma *MenuActionResolvable[Context]) Resolve(ctx Context) *MenuActionConcrete {
	subActions := make([]action.IActionConcrete, 0)
	for _, subAction := range rma.SubActions {
		subActions = append(subActions, subAction.Resolve(ctx.GetWriter(), ctx.GetRequest()))
	}
	return &MenuActionConcrete{
		Action:     rma.Action.Resolve(ctx.GetWriter(), ctx.GetRequest()),
		SubActions: subActions,
	}
}

func NewResolvableMenuAction[Context context.CustomContext](a action.ActionResolvable[Context]) *MenuActionResolvable[Context] {
	return &MenuActionResolvable[Context]{
		Action:     a,
		SubActions: make([]action.ActionResolvable[Context], 0),
	}
}

func NewNestedResolvableMenuAction[Context context.CustomContext](action action.ActionResolvable[Context], subActions ...action.ActionResolvable[Context]) *MenuActionResolvable[Context] {
	return &MenuActionResolvable[Context]{
		Action:     action,
		SubActions: subActions,
	}
}
