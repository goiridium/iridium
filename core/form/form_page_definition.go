package form

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxaction"
)

type FormPageDefinition[T core.Model] struct {
	FormDefinitionResolvable[T]
	HeaderActionsArr []actions.ActionResolvable[*ctxaction.RecordActionContext[T], *ctxaction.RecordActionContext[T], T]
}

func NewFormPageDefinition[T core.Model]() *FormPageDefinition[T] {
	return &FormPageDefinition[T]{
		HeaderActionsArr: make([]actions.ActionResolvable[*ctxaction.RecordActionContext[T], *ctxaction.RecordActionContext[T], T], 0),
	}
}

func (brf *FormPageDefinition[T]) HeaderActions(actions ...actions.ActionResolvable[*ctxaction.RecordActionContext[T], *ctxaction.RecordActionContext[T], T]) *FormPageDefinition[T] {
	brf.HeaderActionsArr = actions
	return brf
}
