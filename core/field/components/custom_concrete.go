package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/rules"

	"github.com/iridiumgo/iridium/core/field"
)

type CustomConcrete struct {
	*field.BaseFormFieldConcrete
	TemplComponent templ.Component
}

func (i *CustomConcrete) GetName() string {
	return i.FormPathNameStr
}

func NewCustomConcrete(name string) *CustomConcrete {
	return &CustomConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
	}
}

func (cc *CustomConcrete) Component() templ.Component {
	if cc.TemplComponent == nil {
		return templ.NopComponent
	}
	return cc.TemplComponent
}

func (cc *CustomConcrete) GenerateImplicitRules() []rules.IRule {
	if cc.ImplicitRulesBool == false {
		return []rules.IRule{}
	}
	return cc.BaseFormFieldConcrete.GenerateImplicitRules()
}
