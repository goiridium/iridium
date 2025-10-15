package actions

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/core/blocks"
)

type ActionConcrete struct {
	ActionRoute
	ButtonObj    blocks.ButtonConcrete
	TextStr      string
	AttributeMap map[string]any
}

func (ac *ActionConcrete) GetName() string {
	return ac.NameStr
}

func (ac *ActionConcrete) GetAttributes() templ.Attributes {
	return ac.AttributeMap
}
