package fields

import "iridium/core"

type Select struct {
	core.BaseField
	title   string
	options map[string]string
}

func NewSelect(name string) *Select {
	return &Select{
		BaseField: core.BaseField{
			Name:        name,
			StructField: name,
		},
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

func (s *Select) SetAttributes(attributes map[string]any) *Select {
	s.BaseField.Attributes = attributes
	return s
}
