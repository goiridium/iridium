package components

import (
	"github.com/a-h/templ"
	field2 "github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/rules"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type TimeConcrete struct {
	*field.BaseFormFieldConcrete
	*field2.TimeBlock
}

func (i *TimeConcrete) GetName() string {
	return i.FormPathNameStr
}

func NewTimeConcrete(name string) *TimeConcrete {
	return &TimeConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		TimeBlock:             field2.NewTimeBlock(),
	}
}

func (i *TimeConcrete) GenerateImplicitRules() []rules.IRule {
	if i.ImplicitRulesBool == false {
		return []rules.IRule{}
	}
	outRules := i.BaseFormFieldConcrete.GenerateImplicitRules()

	return outRules
}

func (cr *TimeConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormTimePicker, cr)
}
