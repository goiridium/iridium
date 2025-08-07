package field

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseResolvableField[M any, Context context.FieldContext[M], ValType string] struct {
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

func (bf *BaseResolvableField[M, Context]) IGetDefaultValue() string {
	return bf.DefaultValue.Get(nil)
}

func (bf *BaseResolvableField[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) BaseConcreteField {
	currentValue := bf.GetCurrentValueFromContext(context)

	bcf := BaseConcreteField{
		Name:         bf.Name,
		Value:        currentValue,
		Label:        bf.Label.Get(context),
		columnSpan:   bf.ColumnSpan.Get(context),
		DefaultValue: bf.DefaultValue.Get(context),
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

func (bf *BaseResolvableField[M, Context]) GetCurrentValueFromContext(context *context.FieldContext[M]) string {
	var currentValue string
	if val := context.Get(bf.GetKey()); val != nil {
		currentValue = fmt.Sprintf("%v", val)
	} else {
		currentValue = bf.DefaultValue.Get(context)
	}
	return currentValue
}

func (bf *BaseResolvableField[M, Context]) Validate(context *context.FieldContext[M]) (bool, string, string) {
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
