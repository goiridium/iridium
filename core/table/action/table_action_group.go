package action

import "github.com/asosick/iridium/core/action"

type ActionGroup[M any] struct {
	actions []action.ResolvableAction[M]
}

func NewActionGroup[M any](actions ...action.ResolvableAction[M]) ActionGroup[M] {
	return ActionGroup[M]{
		actions: actions,
	}
}
