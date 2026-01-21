package actions

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/blocks"
)

type ActionConcrete struct {
	ActionRoute
	ButtonObj *blocks.ButtonConcrete
}

func (ac *ActionConcrete) GetButtonBlock() *blocks.ButtonConcrete {
	return ac.ButtonObj
}

func (ac *ActionConcrete) Component() templ.Component {
	return ac.ButtonObj.Component()
}

func (ac *ActionConcrete) Copy() *ActionConcrete {
	return &ActionConcrete{
		ActionRoute: *ac.ActionRoute.DeepCopy(),
		ButtonObj:   ac.ButtonObj.Copy(),
	}
}
