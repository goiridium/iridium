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
			NameStr: name,
		},
		active: false,
	}
}

func (s *Switch) SetLabel(label string) *Switch {
	s.LabelStr = label
	return s
}

func (s *Switch) SetName(n string) *Switch {
	s.NameStr = n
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
	s.BaseConcreteField.AttributesMap = attributes
	return s
}
