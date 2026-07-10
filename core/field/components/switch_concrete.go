package components

import (
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/rules"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type SwitchConcrete struct {
	*field.BaseFormFieldConcrete
	*bfield.SwitchBlock
}

func NewSwitchConcrete(name string) *SwitchConcrete {
	return &SwitchConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		SwitchBlock:           bfield.NewSwitchBlock(),
	}
}

func (i *SwitchConcrete) GetName() string {
	return i.DataPathStr
}

// Local Setters

func (cr *SwitchConcrete) Checkbox() *SwitchConcrete {
	cr.CheckboxBool = true
	return cr
}

func (swc *SwitchConcrete) IsSwitched() bool {
	val := swc.GetSingleValue()
	if val == "" {
		return false
	}
	val = strings.ToLower(val)
	if val == "true" || val == "1" || val == "yes" || val == "on" {
		return true
	}
	return false
}

// Inherited Setters

func (cr *SwitchConcrete) Label(label string) *SwitchConcrete {
	cr.LabelStr = label
	return cr
}

func (cr *SwitchConcrete) Attributes(attributes map[string]any) *SwitchConcrete {
	cr.AttributesMap = attributes
	return cr
}

func (cr *SwitchConcrete) GenerateImplicitRules() []rules.IRule {
	if cr.ImplicitRulesBool == false {
		return []rules.IRule{}
	}

	outRules := cr.BaseFormFieldConcrete.GenerateImplicitRules()
	outRules = append(outRules, rules.Single())
	outRules = append(outRules, rules.Boolean())
	return outRules
}

// Inherited Getters

func (cr *SwitchConcrete) Component() templ.Component {
	if cr.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormSwitch, cr)
}
