package core

import (
	"github.com/a-h/templ"
	"iridium/core/util"
)

type ResolvableFieldLayout[Context any] interface {
	GetFields() []ResolvableField[Context]
	GetColumns() map[string]int
}

type FieldLayout interface {
	GetFields() []Field
	GetColumns() map[string]int
}

type Field interface {
	Component() templ.Component
	GetColumnSpan() map[string]int
	GetDefaultValue() string // And this one for getting the value
	SetDefaultValue(defaultValue string) *BaseField
	SetDisabled(disabled bool) *BaseField
	IsDisabled() bool
	GetLabel() string
	GetName() string
	GetValue() string
	GetAttributes() templ.Attributes
}

type ResolvableField[Context any] interface {
	GetKey() string
	Resolve(context *Context) Field
	Component(context *Context) templ.Component
	ISetDisabled(disabled bool)
	ISetDefaultValue(defaultValue string)
	//Resolve(context *context.FieldContext) BaseResolvableField
}

type BaseResolvableField[Context any] struct {
	Name         string
	Value        util.Resolvable[Context, string]
	Label        util.Resolvable[Context, string]
	ColumnSpan   util.Resolvable[Context, map[string]int]
	DefaultValue util.Resolvable[Context, string]
	Disabled     util.Resolvable[Context, bool]
	Attributes   util.Resolvable[Context, templ.Attributes]
}

type BaseResolvableFieldLayout[Context any] struct {
	BaseResolvableField[Context]
	Fields  []ResolvableField[Context]
	Columns util.Resolvable[Context, map[string]int]
}

func (brfl *BaseResolvableFieldLayout[Context]) GetFields() []ResolvableField[Context] {
	return brfl.Fields
}

func (brfl *BaseResolvableFieldLayout[Context]) GetColumns(context *Context) map[string]int {
	return brfl.Columns.Get(context)
}

type BaseFieldLayout struct {
	BaseField
	Fields  []Field
	Columns map[string]int
}

func (brfl *BaseResolvableFieldLayout[Context]) Resolve(context *Context) BaseFieldLayout {
	var fields = make([]Field, 0)
	for _, field := range brfl.Fields {
		fields = append(fields, field.Resolve(context))
	}
	return BaseFieldLayout{
		BaseField: brfl.BaseResolvableField.Resolve(context),
		Fields:    fields,
		Columns:   brfl.Columns.Get(context),
	}
}

func (bf *BaseResolvableField[Context]) GetKey() string {
	return bf.Name
}

func (bf *BaseResolvableField[Context]) ISetDisabled(disabled bool) {
	bf.Disabled = util.Resolvable[Context, bool]{StaticValue: disabled, IsStatic: true}
}

func (bf *BaseResolvableField[Context]) ISetDefaultValue(defaultValue string) {
	bf.DefaultValue = util.Resolvable[Context, string]{StaticValue: defaultValue, IsStatic: true}
}

func (bf *BaseResolvableField[Context]) Resolve(context *Context) BaseField {
	return BaseField{
		Name:         bf.Name,
		Value:        bf.Value.Get(context),
		Label:        bf.Label.Get(context),
		columnSpan:   bf.ColumnSpan.Get(context),
		DefaultValue: bf.DefaultValue.Get(context),
		Disabled:     bf.Disabled.Get(context),
		Attributes:   bf.Attributes.Get(context),
	}
}

type BaseField struct {
	Name         string
	Value        string
	Label        string
	columnSpan   map[string]int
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
