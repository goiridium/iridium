package form

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxAction"
)

type FormPageDefinition[T core.Model] struct {
	FormDefinitionResolvable[T]
	HeaderActionsArr []actions.ActionResolvable[*ctxAction.RecordActionContext[T], *ctxAction.RecordActionContext[T], T]
}

func NewFormPageDefinition[T core.Model]() *FormPageDefinition[T] {
	return &FormPageDefinition[T]{
		HeaderActionsArr: make([]actions.ActionResolvable[*ctxAction.RecordActionContext[T], *ctxAction.RecordActionContext[T], T], 0),
	}
}

func (brf *FormPageDefinition[T]) HeaderActions(actions ...actions.ActionResolvable[*ctxAction.RecordActionContext[T], *ctxAction.RecordActionContext[T], T]) *FormPageDefinition[T] {
	brf.HeaderActionsArr = actions
	return brf
}
