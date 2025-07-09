package fields

import "iridium/core"

type Select struct {
	core.BaseField
	title   string
	options map[string]string
}

func NewSelect() *Select {
	return &Select{
		title:   "Select",
		options: map[string]string{},
	}
}

func (i *Select) Options(options map[string]string) *Select {
	i.options = options
	return i
}

// Override
func (s *Select) ColumnSpan(spans interface{}) *Select {
	s.BaseField.ColumnSpan(spans)
	return s
}
