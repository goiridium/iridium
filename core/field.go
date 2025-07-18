package core

import "github.com/a-h/templ"

type Field interface {
	Component() templ.Component
	GetColumnSpan() map[string]int
	GetStructField() string
	GetDefaultValue() string // And this one for getting the value
	SetDefaultValue(defaultValue string) *BaseField
	SetDisabled(disabled bool) *BaseField
	IsDisabled() bool
	GetLabel() string
	GetName() string
	GetValue() string
	GetAttributes() templ.Attributes
}

type BaseField struct {
	Name         string
	Value        string
	Label        string
	columnSpan   map[string]int
	StructField  string
	DefaultValue string // Add this field
	Disabled     bool
	Attributes   templ.Attributes
}

func (bf *BaseField) Component() templ.Component {
	return templ.NopComponent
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

func (bf *BaseField) GetStructField() string {
	return bf.StructField
}

func (bf *BaseField) GetDefaultValue() string {
	return bf.DefaultValue
}

func (bf *BaseField) IsDisabled() bool {
	return bf.Disabled
}

func (bf *BaseField) GetLabel() string {
	return bf.Label
}

func (bf *BaseField) GetName() string {
	return bf.Name
}

func (bf *BaseField) GetValue() string {
	return bf.Value
}

func (bf *BaseField) GetAttributes() templ.Attributes {
	return bf.Attributes
}

func (bf *BaseField) SetName(name string) *BaseField {
	bf.Name = name
	return bf
}

func (bf *BaseField) SetDefaultValue(defaultValue string) *BaseField {
	bf.DefaultValue = defaultValue
	return bf
}

func (bf *BaseField) SetDisabled(disabled bool) *BaseField {
	bf.Disabled = disabled
	return bf
}
