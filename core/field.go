package core

import "github.com/a-h/templ"

type Field interface {
	Component() templ.Component
	GetColumnSpan() map[string]int

	GetStructField() string
	SetStructField(string)

	SetDefaultValue(string)  // Add this method
	GetDefaultValue() string // And this one for getting the value

	SetDisabled(bool)
	IsDisabled() bool

	SetLabel(string) Field
	GetLabel() string

	SetName(string) Field
	GetName() string
}

type BaseField struct {
	Name         string
	Label        string
	columnSpan   map[string]int
	StructField  string
	DefaultValue string // Add this field
	Disabled     bool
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

func (bf *BaseField) SetStructField(field string) {
	bf.StructField = field
}

func (bf *BaseField) SetDefaultValue(value string) {
	bf.DefaultValue = value
}

func (bf *BaseField) GetDefaultValue() string {
	return bf.DefaultValue
}

func (bf *BaseField) SetDisabled(disabled bool) {
	bf.Disabled = disabled
}

func (bf *BaseField) IsDisabled() bool {
	return bf.Disabled
}

func (bf *BaseField) SetLabel(label string) Field {
	bf.Label = label
	return bf
}

func (bf *BaseField) GetLabel() string {
	return bf.Label
}

func (bf *BaseField) SetName(name string) Field {
	bf.Name = name
	return bf
}

func (bf *BaseField) GetName() string {
	return bf.Name
}
