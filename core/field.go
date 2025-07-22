package core

import (
	"github.com/a-h/templ"
	"iridium/core/context"
	"iridium/core/util"
)

type ResolvableFieldLayout[Context any] interface {
	GetFields() []ResolvableField[Context]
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
	HasFailedValidation() bool
	GetValidationMessage() string
	GetAttributes() templ.Attributes
}

type ResolvableField[Context any] interface {
	GetKey() string
	Resolve(context *Context) Field
	Component(context *Context) templ.Component
	ISetDisabled(disabled bool)
	ISetDefaultValue(defaultValue string)
	IGetDefaultValue() string
}

type BaseResolvableField[M any, Context context.FieldContext[M]] struct {
	Name            string
	Value           util.Resolvable[context.FieldContext[M], string]
	Label           util.Resolvable[context.FieldContext[M], string]
	ColumnSpan      util.Resolvable[context.FieldContext[M], map[string]int]
	DefaultValue    util.Resolvable[context.FieldContext[M], string]
	Disabled        util.Resolvable[context.FieldContext[M], bool]
	ValidationFuncs []func(ctx *context.FieldContext[M], value string) (bool, string)
	Attributes      util.Resolvable[context.FieldContext[M], templ.Attributes]
}

func (bf *BaseResolvableField[M, Context]) GetKey() string {
	return bf.Name
}

func (bf *BaseResolvableField[M, Context]) ISetDisabled(disabled bool) {
	bf.Disabled = util.Resolvable[context.FieldContext[M], bool]{StaticValue: disabled, IsStatic: true}
}

func (bf *BaseResolvableField[M, Context]) ISetDefaultValue(defaultValue string) {
	bf.DefaultValue = util.Resolvable[context.FieldContext[M], string]{StaticValue: defaultValue, IsStatic: true}
}

func (bf *BaseResolvableField[M, Context]) IGetDefaultValue() string {
	return bf.DefaultValue.Get(nil)
}

func (bf *BaseResolvableField[M, Context]) Resolve(context *context.FieldContext[M]) BaseField {
	var currentValue string
	if val := context.Get(bf.GetKey()); val != nil {
		currentValue, _ = val.(string)
	} else {
		currentValue = bf.DefaultValue.Get(context)
	}

	var passed = true
	var validationMessage string
	for _, validationFunc := range bf.ValidationFuncs {
		ok, errorMessage := validationFunc(context, currentValue)
		if ok != true {
			passed = false
			validationMessage = errorMessage
			break
		}
	}
	return BaseField{
		Name:              bf.Name,
		Value:             currentValue,
		Label:             bf.Label.Get(context),
		columnSpan:        bf.ColumnSpan.Get(context),
		DefaultValue:      bf.DefaultValue.Get(context),
		Disabled:          bf.Disabled.Get(context),
		FailedValidation:  !passed,
		ValidationMessage: validationMessage,
		Attributes:        bf.Attributes.Get(context),
	}
}

type BaseField struct {
	Name              string
	Value             string
	Label             string
	FailedValidation  bool
	ValidationMessage string
	columnSpan        map[string]int
	DefaultValue      string // Add this field
	Disabled          bool
	Attributes        templ.Attributes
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

func (bf *BaseField) HasFailedValidation() bool {
	return bf.FailedValidation
}

func (bf *BaseField) GetValidationMessage() string {
	return bf.ValidationMessage
}
