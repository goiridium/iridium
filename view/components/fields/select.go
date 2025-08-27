package fields

import (
	"github.com/asosick/iridium/core/field"
)

type Select struct {
	field.BaseConcreteField
	title   string
	options map[string]string
}

func NewSelect(name string) *Select {
	return &Select{
		BaseConcreteField: field.BaseConcreteField{
			NameStr: name,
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
	s.BaseConcreteField.ColumnSpan(spans)
	return s
}

func (s *Select) SetAttributes(attributes map[string]any) *Select {
	s.BaseConcreteField.AttributesMap = attributes
	return s
}
