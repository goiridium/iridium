package action

import "github.com/iridiumgo/iridium/core/action"

type Action struct {
	action.ActionConcrete
}

func NewAction(concreteAction action.ActionConcrete) *Action {
	return &Action{
		ActionConcrete: concreteAction,
	}
}
