package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/rules"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
)

type RadioConcrete struct {
	*field.BaseFormFieldConcrete
	*bfield.RadioBlock
}

func NewRadioConcrete(name string) *RadioConcrete {
	return &RadioConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		RadioBlock:            bfield.NewRadioBlock(),
	}
}

func (i *RadioConcrete) GetName() string {
	return i.DataPathStr
}

func (cr *RadioConcrete) Options(options collections.IOrderedMap[string, string]) *RadioConcrete {
	cr.OptionsMap = options
	return cr
}

func (cr *RadioConcrete) OptionsRandom(options map[string]string) *RadioConcrete {
	cr.OptionsMap = collections.NewUnorderedMap(options)
	return cr
}

func (cr *RadioConcrete) SetOptionAttributes(attributes map[string]templ.Attributes) *RadioConcrete {
	cr.OptionAttributesMap = attributes
	return cr
}

func (cr *RadioConcrete) GenerateImplicitRules() []rules.IRule {
	if cr.ImplicitRulesBool == false {
		return []rules.IRule{}
	}
	outRules := cr.BaseFormFieldConcrete.GenerateImplicitRules()
	if !cr.MultipleBool {
		outRules = append(outRules, rules.Single())
	}
	outRules = append(outRules, rules.In(cr.OptionsMap.Keys()))

	return outRules
}

func (cr *RadioConcrete) Component() templ.Component {
	if cr.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormRadio, cr)
}
