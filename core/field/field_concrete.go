package field

import (
	"github.com/a-h/templ"
)

type BaseConcreteField struct {
	NameStr              string
	RequiredBool         bool
	ValueArr             []string
	LabelStr             string
	FailedValidationBool bool
	ValidationMessageStr string
	ColumnSpanMap        map[string]int
	DefaultValueArr      []string // Add this field
	DisabledBool         bool
	AttributesMap        templ.Attributes
}

func NewBaseConcreteField(name string) *BaseConcreteField {
	return &BaseConcreteField{
		NameStr:         name,
		ValueArr:        []string{},
		DefaultValueArr: []string{},
		ColumnSpanMap:   map[string]int{},
		AttributesMap:   templ.Attributes{},
	}
}

func (bf *BaseConcreteField) Component() templ.Component {
	return templ.NopComponent
}

func (bf *BaseConcreteField) GetColumnSpan() map[string]int {
	if bf.ColumnSpanMap == nil {
		return map[string]int{}
	}
	return bf.ColumnSpanMap
}

func (bf *BaseConcreteField) ColumnSpan(spans interface{}) *BaseConcreteField {
	switch v := spans.(type) {
	case int:
		// If an integer is passed, set it for all breakpoints
		bf.ColumnSpanMap = map[string]int{"xs": v}
	case map[string]int:
		// If a map is passed, use it as-is
		bf.ColumnSpanMap = v
	}
	return bf
}

func (bf *BaseConcreteField) GetDefaultValue() []string {
	return bf.DefaultValueArr
}

func (bf *BaseConcreteField) IsDisabled() bool {
	return bf.DisabledBool
}

func (bf *BaseConcreteField) GetLabel() string {
	return bf.LabelStr
}

func (bf *BaseConcreteField) GetName() string {
	return bf.NameStr
}

func (bf *BaseConcreteField) GetValue() []string {
	return bf.ValueArr
}

func (bf *BaseConcreteField) GetAttributes() templ.Attributes {
	return bf.AttributesMap
}

func (bf *BaseConcreteField) SetName(name string) *BaseConcreteField {
	bf.NameStr = name
	return bf
}

func (bf *BaseConcreteField) SetDefaultValue(defaultValue []string) *BaseConcreteField {
	bf.DefaultValueArr = defaultValue
	return bf
}

func (bf *BaseConcreteField) SetDisabled(disabled bool) *BaseConcreteField {
	bf.DisabledBool = disabled
	return bf
}

func (bf *BaseConcreteField) HasFailedValidation() bool {
	return bf.FailedValidationBool
}

func (bf *BaseConcreteField) GetValidationMessage() string {
	return bf.ValidationMessageStr
}

func (bf *BaseConcreteField) GetSingleValue() string {
	if len(bf.ValueArr) > 0 {
		return bf.ValueArr[0]
	}
	return ""
}
