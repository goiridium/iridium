package field

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/util"
)

type BaseResolvableField[M any, Context context.FieldContext[M]] struct {
	Name                string
	Value               util.Resolvable[context.FieldContext[M], []string]
	Label               util.Resolvable[context.FieldContext[M], string]
	ColumnSpan          util.Resolvable[context.FieldContext[M], map[string]int]
	DefaultValue        util.Resolvable[context.FieldContext[M], []string]
	Disabled            util.Resolvable[context.FieldContext[M], bool]
	ValidationFuncs     []rules.ValidationCallback[M]
	Attributes          util.Resolvable[context.FieldContext[M], templ.Attributes]
	AfterStateHydrated_ func(state []string, ctx *context.FieldContext[M]) ([]string, error)
	AfterStateUpdated_  func(state []string, ctx *context.FieldContext[M]) ([]string, error)
}

func (bf *BaseResolvableField[M, Context]) GetKey() string {
	return bf.Name
}

func (bf *BaseResolvableField[M, Context]) IGetDefaultValue() []string {
	return bf.DefaultValue.Get(nil)
}

func (bf *BaseResolvableField[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) BaseConcreteField {
	currentValue := bf.GetCurrentValueFromContext(context)

	disabled := false
	if context.Operation == enum.FormOperationView {
		disabled = true
	} else {
		disabled = bf.Disabled.Get(context)
	}

	bcf := BaseConcreteField{
		Name:         bf.Name,
		Value:        currentValue,
		Label:        bf.Label.Get(context),
		columnSpan:   bf.ColumnSpan.Get(context),
		DefaultValue: bf.DefaultValue.Get(context),
		Disabled:     disabled,
		Attributes:   bf.Attributes.Get(context),
	}
	if withValidation {
		passed, _, validationMessage := bf.Validate(context)
		bcf.FailedValidation = !passed
		bcf.ValidationMessage = validationMessage
	}
	return bcf
}

func (bf *BaseResolvableField[M, Context]) GetCurrentValueFromContext(context *context.FieldContext[M]) []string {
	var currentValue []string
	if val, _ := context.GetArr(bf.GetKey()); val != nil {
		currentValue = val
	} else {
		currentValue = bf.DefaultValue.Get(context)
	}
	return currentValue
}

func (bf *BaseResolvableField[M, Context]) Validate(context *context.FieldContext[M]) (bool, []string, string) {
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

func (bf *BaseResolvableField[M, Context]) Copy() BaseResolvableField[M, Context] {
	return BaseResolvableField[M, Context]{
		Name:                bf.Name,
		Value:               bf.Value,
		Label:               bf.Label,
		ColumnSpan:          bf.ColumnSpan,
		DefaultValue:        bf.DefaultValue,
		Disabled:            bf.Disabled,
		ValidationFuncs:     bf.ValidationFuncs,
		Attributes:          bf.Attributes,
		AfterStateHydrated_: bf.AfterStateHydrated_,
		AfterStateUpdated_:  bf.AfterStateUpdated_,
	}
}
