package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/rules"
)

type SelectNativeConcrete struct {
	*field.BaseFormFieldConcrete
	*bfield.SelectNativeBlock
}

func NewSelectNativeConcrete(name string) *SelectNativeConcrete {
	return &SelectNativeConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		SelectNativeBlock:     bfield.NewSelectNativeBlock(),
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
	if len(i.DisabledOptionKeysArr) > 0 {
		outRules = append(outRules, rules.NotIn(i.DisabledOptionKeysArr))
	}
	outRules = append(outRules, rules.Single())

	return outRules
}

func (i *SelectNativeConcrete) Component() templ.Component {
	if i.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormSelectNative, i)
}
