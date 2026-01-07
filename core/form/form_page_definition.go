package form

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
)

type FormPageDefinition[T core.Model] struct {
	FormDefinitionResolvable[T]
	HeaderActionsArr []actions.ActionResolvable[*context.RecordActionContext[T], *context.RecordActionContext[T], T]
}

func NewFormPageDefinition[T core.Model]() *FormPageDefinition[T] {
	return &FormPageDefinition[T]{
		HeaderActionsArr: make([]actions.ActionResolvable[*context.RecordActionContext[T], *context.RecordActionContext[T], T], 0),
	}
}

func (brf *FormPageDefinition[T]) HeaderActions(actions ...actions.ActionResolvable[*context.RecordActionContext[T], *context.RecordActionContext[T], T]) *FormPageDefinition[T] {
	brf.HeaderActionsArr = actions
	return brf
}
