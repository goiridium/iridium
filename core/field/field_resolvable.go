package field

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseResolvableField[M any, Context context.FieldContext[M], ValType any] struct {
	Name            string
	Value           util.Resolvable[context.FieldContext[M], ValType]
	Label           util.Resolvable[context.FieldContext[M], string]
	ColumnSpan      util.Resolvable[context.FieldContext[M], map[string]int]
	DefaultValue    util.Resolvable[context.FieldContext[M], ValType]
	Disabled        util.Resolvable[context.FieldContext[M], bool]
	ValidationFuncs []func(ctx *context.FieldContext[M], value ValType) (bool, string)
	Attributes      util.Resolvable[context.FieldContext[M], templ.Attributes]
}

func (bf *BaseResolvableField[M, Context, ValType]) GetKey() string {
	return bf.Name
}

func (bf *BaseResolvableField[M, Context, ValType]) IGetDefaultValue() string {
	return bf.DefaultValue.Get(nil)
}

func (bf *BaseResolvableField[M, Context, ValType]) Resolve(context *context.FieldContext[M], withValidation bool) BaseConcreteField {
	currentValue := bf.GetCurrentValueFromContext(context)

	bcf := BaseConcreteField{
		Name:         bf.Name,
		Value:        ConvertValueToStringArray(currentValue),
		Label:        bf.Label.Get(context),
		columnSpan:   bf.ColumnSpan.Get(context),
		DefaultValue: ConvertValueToStringArray(bf.DefaultValue.Get(context)),
		Disabled:     bf.Disabled.Get(context),
		Attributes:   bf.Attributes.Get(context),
	}
	if withValidation {
		passed, _, validationMessage := bf.Validate(context)
		bcf.FailedValidation = !passed
		bcf.ValidationMessage = validationMessage
	}
	return bcf
}

func ConvertValueToStringArray(value any) []string {
	switch v := value.(type) {
	case []string:
		return v
	case string:
		return []string{v}
	default:
		return []string{fmt.Sprint(v)}
	}
}

func (bf *BaseResolvableField[M, Context, ValType]) GetCurrentValueFromContext(context *context.FieldContext[M]) ValType {
	var currentValue ValType
	if val := context.Get(bf.GetKey()); val != nil {
		currentValue = val.(ValType)
	} else {
		currentValue = bf.DefaultValue.Get(context)
	}
	return currentValue
}

func (bf *BaseResolvableField[M, Context, ValType]) Validate(context *context.FieldContext[M]) (bool, string, string) {
	value := bf.GetCurrentValueFromContext(context)

	var passed = true
	var validationMessage string
	for _, validationFunc := range bf.ValidationFuncs {
		ok, errorMessage := validationFunc(context, value)
		if ok != true {
			passed = false
			validationMessage = errorMessage
			break
		}
	}
	return passed, value, validationMessage
}
