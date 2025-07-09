package actions

import (
	"iridium/core"
)

type CreateAction struct {
	core.BaseAction
}

func (ca *CreateAction) SetAction(f func()) core.Action {
	ca.BaseAction.SetAction(f)
	return ca
}

func NewCreateAction() *CreateAction {
	return &CreateAction{}
}
