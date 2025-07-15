package fields

import "iridium/core"

type Switch struct {
	core.BaseField
	active     bool
	defaultVal bool
	CheckBox   bool
}

func NewSwitch(name string) *Switch {
	return &Switch{
		BaseField: core.BaseField{
			Name:        name,
			StructField: name,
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
	s.BaseField.ColumnSpan(spans)
	return s
}

func (s *Switch) SetAttributes(attributes map[string]any) *Switch {
	s.BaseField.Attributes = attributes
	return s
}
