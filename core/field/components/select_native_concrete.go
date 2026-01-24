package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	field2 "github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/rules"
)

type SelectNativeConcrete struct {
	*field.BaseFormFieldConcrete
	*field2.SelectNativeBlock
}

func NewSelectNativeConcrete(name string) *SelectNativeConcrete {
	return &SelectNativeConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		SelectNativeBlock:     field2.NewSelectNativeBlock(),
	}
}

func (i *SelectNativeConcrete) Options(options collections.IOrderedMap[string, string]) *SelectNativeConcrete {
	i.OptionsArr = options
	return i
}

func (i *SelectNativeConcrete) GenerateImplicitRules() []rules.IRule {
	if i.ImplicitRulesBool == false {
		return []rules.IRule{}
	}
	outRules := i.BaseFormFieldConcrete.GenerateImplicitRules()

	outRules = append(outRules, rules.In(i.OptionsArr.Keys()))
	outRules = append(outRules, rules.Single())

	return outRules
}

func (i *SelectNativeConcrete) Component() templ.Component {
	if i.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormSelectNative, i)
}
