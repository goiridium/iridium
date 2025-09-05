package fields

import (
	"github.com/asosick/iridium/core/field"
)

type Select struct {
	field.BaseFieldConcrete
	title   string
	options map[string]string
}

func NewSelect(name string) *Select {
	return &Select{
		BaseFieldConcrete: field.BaseFieldConcrete{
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
	s.BaseFieldConcrete.ColumnSpan(spans)
	return s
}

func (s *Select) SetAttributes(attributes map[string]any) *Select {
	s.BaseFieldConcrete.AttributesMap = attributes
	return s
}
