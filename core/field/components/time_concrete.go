package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/rules"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type TimeConcrete struct {
	*field.BaseFormFieldConcrete
	*bfield.TimeBlock
}

func (i *TimeConcrete) GetName() string {
	return i.DataPathStr
}

func NewTimeConcrete(name string) *TimeConcrete {
	return &TimeConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		TimeBlock:             bfield.NewTimeBlock(),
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
		outRules = append(outRules, rules.TimeBeforeOrEqual(*i.MaxDateT))
	}
	if i.MinDateT != nil {
		outRules = append(outRules, rules.TimeAfterOrEqual(*i.MinDateT))
	}
	if len(i.WhitelistDatesT) > 0 {
		outRules = append(outRules, rules.TimeInDates(i.WhitelistDatesT))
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
