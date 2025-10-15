package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type SwitchConcrete struct {
	field.BaseFormFieldConcrete
	CheckBoxBool bool
}

func NewSwitchConcrete(name string) *SwitchConcrete {
	return &SwitchConcrete{
		BaseFormFieldConcrete: field.BaseFormFieldConcrete{
			BaseFieldConcrete: field.BaseFieldConcrete{
				NameStr: name,
			},
		},
	}
}

// Local Setters

func (cr *SwitchConcrete) CheckBox() *SwitchConcrete {
	cr.CheckBoxBool = true
	return cr
}

func (cr *SwitchConcrete) IsCheckBox() bool {
	return cr.CheckBoxBool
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

// Inherited Getters

func (cr *SwitchConcrete) GetDebounceRate() string {
	return cr.CDebounce
}

func (cr *SwitchConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Switch, cr)
}
