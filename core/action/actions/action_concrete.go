package actions

import "github.com/a-h/templ"

type ActionConcrete struct {
	ActionRoute
	TextStr      string
	AttributeMap map[string]any
}

func (ac *ActionConcrete) GetName() string {
	return ac.NameStr
}

func (ac *ActionConcrete) GetAttributes() templ.Attributes {
	return ac.AttributeMap
}
