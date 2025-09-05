package menu

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
)

type MenuActionResolvable struct {
	Action     action.ActionResolvable[context.ActionContext]
	SubActions []action.ActionResolvable[context.ActionContext]
}

func (rma *MenuActionResolvable) Resolve(context *context.ActionContext) *MenuActionConcrete {
	subActions := make([]action.IActionConcrete, 0)
	for _, subAction := range rma.SubActions {
		subActions = append(subActions, subAction.Resolve(context.Writer, context.Request))
	}
	return &MenuActionConcrete{
		Action:     rma.Action.Resolve(context.Writer, context.Request),
		SubActions: subActions,
	}
}

func NewResolvableMenuAction(a action.ActionResolvable[context.ActionContext]) *MenuActionResolvable {
	return &MenuActionResolvable{
		Action:     a,
		SubActions: make([]action.ActionResolvable[context.ActionContext], 0),
	}
}

func NewNestedResolvableMenuAction(action action.ActionResolvable[context.ActionContext], subActions ...action.ActionResolvable[context.ActionContext]) *MenuActionResolvable {
	return &MenuActionResolvable{
		Action:     action,
		SubActions: subActions,
	}
}
