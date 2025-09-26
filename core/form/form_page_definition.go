package form

import (
	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/context"
)

type FormPageDefinition[T any] struct {
	FormDefinition[T]
	HeaderActionsArr []action.ActionResolvable[*context.RecordActionContext[T]]
}

func NewFormPageDefinition[T any]() *FormPageDefinition[T] {
	return &FormPageDefinition[T]{
		HeaderActionsArr: make([]action.ActionResolvable[*context.RecordActionContext[T]], 0),
	}
}

func (brf *FormPageDefinition[T]) HeaderActions(actions ...action.ActionResolvable[*context.RecordActionContext[T]]) *FormPageDefinition[T] {
	brf.HeaderActionsArr = actions
	return brf
}
