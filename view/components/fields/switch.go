package fields

import "iridium/core"

type Switch struct {
	core.BaseField
	title      string
	active     bool
	defaultVal bool
}

func NewSwitch(field string) *Switch {
	return &Switch{
		BaseField: core.BaseField{
			StructField: field,
		},
		title:  field,
		active: false,
	}
}

func (s *Switch) Title(t string) *Switch {
	s.title = t
	return s
}

func (s *Switch) Active(active bool) *Switch {
	s.active = active
	return s
}

func (s *Switch) Default(defaultVal bool) *Switch {
	s.defaultVal = defaultVal
	return s
}

// Override
func (s *Switch) ColumnSpan(spans interface{}) *Switch {
	s.BaseField.ColumnSpan(spans)
	return s
}
