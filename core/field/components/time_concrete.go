package components

import (
	"github.com/a-h/templ"
	field2 "github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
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

	outRules = append(outRules, rules.DateTime())

	switch i.ModeConst {
	case config.ModeSingle:
		outRules = append(outRules, rules.Single())

	case config.ModeMultiple:

	case config.ModeRange:
	}

	if i.MaxDateT != nil {
		outRules = append(outRules, rules.DateBeforeOrEqual(*i.MaxDateT))
	}
	if i.MinDateT != nil {
		outRules = append(outRules, rules.DateAfterOrEqual(*i.MinDateT))
	}
	if i.HourIncrementInt != 0 {
		outRules = append(outRules, rules.HourIncrement(i.HourIncrementInt))
	}
	if i.MinuteIncrementInt != 0 {
		outRules = append(outRules, rules.MinuteIncrement(i.MinuteIncrementInt))
	}

	return outRules
}

func (cr *TimeConcrete) Component() templ.Component {
	if cr.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormTimePicker, cr)
}
