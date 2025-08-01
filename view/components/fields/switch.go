package fields

import (
	"github.com/asosick/iridium/core/field"
)

type Switch struct {
	field.BaseConcreteField
	active     bool
	defaultVal bool
	CheckBox   bool
}

func NewSwitch(name string) *Switch {
	return &Switch{
		BaseConcreteField: field.BaseConcreteField{
			Name: name,
		},
		active: false,
	}
}

func (s *Switch) SetLabel(label string) *Switch {
	s.Label = label
	return s
}

func (s *Switch) SetName(n string) *Switch {
	s.Name = n
	return s
}

func (s *Switch) SetActive(active bool) *Switch {
	s.active = active
	return s
}

func (s *Switch) SetDefault(defaultVal bool) *Switch {
	s.defaultVal = defaultVal
	return s
}

func (s *Switch) SetCheckBox(check bool) *Switch {
	s.CheckBox = check
	return s
}

// Override
func (s *Switch) ColumnSpan(spans interface{}) *Switch {
	s.BaseConcreteField.ColumnSpan(spans)
	return s
}

func (s *Switch) SetAttributes(attributes map[string]any) *Switch {
	s.BaseConcreteField.Attributes = attributes
	return s
}
