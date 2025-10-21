package form

import (
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
)

type FormPageDefinition[T any] struct {
	FormDefinition[T]
	HeaderActionsArr []actions.ActionResolvable[*context.RecordActionContext[T], *context.RecordActionContext[T]]
}

func NewFormPageDefinition[T any]() *FormPageDefinition[T] {
	return &FormPageDefinition[T]{
		HeaderActionsArr: make([]actions.ActionResolvable[*context.RecordActionContext[T], *context.RecordActionContext[T]], 0),
	}
}

func (brf *FormPageDefinition[T]) HeaderActions(actions ...actions.ActionResolvable[*context.RecordActionContext[T], *context.RecordActionContext[T]]) *FormPageDefinition[T] {
	brf.HeaderActionsArr = actions
	return brf
}
