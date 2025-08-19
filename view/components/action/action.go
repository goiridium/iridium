package action

import "github.com/asosick/iridium/core/action"

type Action struct {
	action.ConcreteAction
}

func NewAction(concreteAction action.ConcreteAction) *Action {
	return &Action{
		ConcreteAction: concreteAction,
	}
}
