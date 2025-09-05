package action

import "github.com/asosick/iridium/core/action"

type Action struct {
	action.ActionConcrete
}

func NewAction(concreteAction action.ActionConcrete) *Action {
	return &Action{
		ActionConcrete: concreteAction,
	}
}
