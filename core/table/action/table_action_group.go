package action

import "github.com/iridiumgo/iridium/core/action"

type ActionGroup[M any] struct {
	actions []action.ActionResolvable[M]
}

func NewActionGroup[M any](actions ...action.ActionResolvable[M]) ActionGroup[M] {
	return ActionGroup[M]{
		actions: actions,
	}
}
