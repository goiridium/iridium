package menu

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
)

type ResolvableMenuAction struct {
	Action     action.ResolvableAction[context.ActionContext]
	SubActions []action.ResolvableAction[context.ActionContext]
}

func (rma *ResolvableMenuAction) Resolve(context *context.ActionContext) *ConcreteMenuAction {
	subActions := make([]action.IConcreteAction, 0)
	for _, subAction := range rma.SubActions {
		subActions = append(subActions, subAction.Resolve(context.Writer, context.Request))
	}
	return &ConcreteMenuAction{
		Action:     rma.Action.Resolve(context.Writer, context.Request),
		SubActions: subActions,
	}
}

func NewResolvableMenuAction(a action.ResolvableAction[context.ActionContext]) *ResolvableMenuAction {
	return &ResolvableMenuAction{
		Action:     a,
		SubActions: make([]action.ResolvableAction[context.ActionContext], 0),
	}
}

func NewNestedResolvableMenuAction(action action.ResolvableAction[context.ActionContext], subActions ...action.ResolvableAction[context.ActionContext]) *ResolvableMenuAction {
	return &ResolvableMenuAction{
		Action:     action,
		SubActions: subActions,
	}
}
