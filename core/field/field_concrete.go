package field

import (
	"github.com/a-h/templ"
)

type BaseConcreteField struct {
	Name              string
	Value             []string
	Label             string
	FailedValidation  bool
	ValidationMessage string
	columnSpan        map[string]int
	DefaultValue      []string // Add this field
	Disabled          bool
	Attributes        templ.Attributes
}

func (bf *BaseConcreteField) Component() templ.Component {
	return templ.NopComponent
}

func (bf *BaseConcreteField) GetColumnSpan() map[string]int {
	if bf.columnSpan == nil {
		return map[string]int{}
	}
	return bf.columnSpan
}

func (bf *BaseConcreteField) ColumnSpan(spans interface{}) *BaseConcreteField {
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

func (bf *BaseConcreteField) GetDefaultValue() []string {
	return bf.DefaultValue
}

func (bf *BaseConcreteField) IsDisabled() bool {
	return bf.Disabled
}

func (bf *BaseConcreteField) GetLabel() string {
	return bf.Label
}

func (bf *BaseConcreteField) GetName() string {
	return bf.Name
}

func (bf *BaseConcreteField) GetValue() []string {
	return bf.Value
}

func (bf *BaseConcreteField) GetAttributes() templ.Attributes {
	return bf.Attributes
}

func (bf *BaseConcreteField) SetName(name string) *BaseConcreteField {
	bf.Name = name
	return bf
}

func (bf *BaseConcreteField) SetDefaultValue(defaultValue []string) *BaseConcreteField {
	bf.DefaultValue = defaultValue
	return bf
}

func (bf *BaseConcreteField) SetDisabled(disabled bool) *BaseConcreteField {
	bf.Disabled = disabled
	return bf
}

func (bf *BaseConcreteField) HasFailedValidation() bool {
	return bf.FailedValidation
}

func (bf *BaseConcreteField) GetValidationMessage() string {
	return bf.ValidationMessage
}

func (bf *BaseConcreteField) GetSingleValue() string {
	if len(bf.Value) > 0 {
		return bf.Value[0]
	}
	return ""
}

//// Based on certain properties, like `live`, we need to set attributes for users
//func (bf *BaseConcreteField) ConfigureAttributes() {
//	if bf.Live
//}
