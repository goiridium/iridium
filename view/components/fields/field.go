package fields

import "github.com/a-h/templ"

type Field interface {
	Component() templ.Component
	GetColumnSpan() map[string]int
}

type BaseField struct {
	columnSpan map[string]int
}

func (bf *BaseField) GetColumnSpan() map[string]int {
	if bf.columnSpan == nil {
		return map[string]int{}
	}
	return bf.columnSpan
}

func (bf *BaseField) ColumnSpan(spans interface{}) *BaseField {
	switch v := spans.(type) {
	case int:
		// If an integer is passed, set it for all breakpoints
		bf.columnSpan = map[string]int{"xs": v}
	case map[string]int:
		// If a map is passed, use it as-is
		bf.columnSpan = v
	}
	return bf
}
