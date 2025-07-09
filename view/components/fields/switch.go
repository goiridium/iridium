package fields

import "iridium/core"

type Switch struct {
	core.BaseField
	title  string
	active bool
}

func NewSwitch() *Switch {
	return &Switch{
		title:  "Switch",
		active: false,
	}
}

func (i *Switch) Title(t string) *Switch {
	i.title = t
	return i
}

func (i *Switch) Active(active bool) *Switch {
	i.active = active
	return i
}

// Override
func (s *Switch) ColumnSpan(spans interface{}) *Switch {
	s.BaseField.ColumnSpan(spans)
	return s
}
