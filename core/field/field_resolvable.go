package field

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/util"
)

type BaseResolvableField[M any, Context context.FieldContext[M]] struct {
	Name                 string
	ValueStr             util.Resolvable[context.FieldContext[M], []string]
	RequiredBool         util.Resolvable[context.FieldContext[M], bool]
	LabelStr             util.Resolvable[context.FieldContext[M], string]
	ColumnSpanMap        util.Resolvable[context.FieldContext[M], map[string]int]
	DefaultValueArr      util.Resolvable[context.FieldContext[M], []string]
	DisabledBool         util.Resolvable[context.FieldContext[M], bool]
	ValidationRulesFn    []rules.ValidationCallback[M]
	AttributesMap        util.Resolvable[context.FieldContext[M], templ.Attributes]
	AfterStateHydratedFn func(state []string, ctx *context.FieldContext[M]) ([]string, error)
	AfterStateUpdatedFn  func(state []string, ctx *context.FieldContext[M]) ([]string, error)
}

func NewBaseResolvableField[M any, Context context.FieldContext[M]](name string) *BaseResolvableField[M, Context] {
	return &BaseResolvableField[M, Context]{
		Name:                 name,
		ValueStr:             util.Resolvable[context.FieldContext[M], []string]{StaticValue: []string{}, IsStatic: true},
		LabelStr:             util.Resolvable[context.FieldContext[M], string]{StaticValue: name, IsStatic: true},
		ColumnSpanMap:        util.Resolvable[context.FieldContext[M], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
		DefaultValueArr:      util.Resolvable[context.FieldContext[M], []string]{StaticValue: []string{}, IsStatic: true},
		ValidationRulesFn:    []rules.ValidationCallback[M]{},
		AttributesMap:        util.Resolvable[context.FieldContext[M], templ.Attributes]{StaticValue: templ.Attributes{}, IsStatic: true},
		AfterStateHydratedFn: func(state []string, ctx *context.FieldContext[M]) ([]string, error) { return state, nil },
		AfterStateUpdatedFn:  func(state []string, ctx *context.FieldContext[M]) ([]string, error) { return state, nil },
	}
}

func (bf *BaseResolvableField[M, Context]) GetKey() string {
	return bf.Name
}

func (bf *BaseResolvableField[M, Context]) IGetDefaultValue() []string {
	return bf.DefaultValueArr.Get(nil)
}

func (bf *BaseResolvableField[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) BaseConcreteField {
	currentValue, ok := context.Data[bf.GetKey()]
	if !ok || currentValue == nil {
		currentValue = bf.DefaultValueArr.Get(context)
	}

	disabled := false
	if context.Operation == enum.FormOperationView {
		disabled = true
	} else {
		disabled = bf.DisabledBool.Get(context)
	}

	bcf := BaseConcreteField{
		NameStr:         bf.Name,
		RequiredBool:    bf.RequiredBool.Get(context),
		ValueArr:        currentValue,
		LabelStr:        bf.LabelStr.Get(context),
		ColumnSpanMap:   bf.ColumnSpanMap.Get(context),
		DefaultValueArr: bf.DefaultValueArr.Get(context),
		DisabledBool:    disabled,
		AttributesMap:   bf.AttributesMap.Get(context),
	}
	if context.WillValidate {
		passed, _, validationMessage := bf.Validate(context)
		bcf.FailedValidationBool = !passed
		bcf.ValidationMessageStr = validationMessage
	}
	return bcf
}

func (bf *BaseResolvableField[M, Context]) GetCurrentValueFromContext(context *context.FieldContext[M]) []string {
	var currentValue []string
	if val, _ := context.GetArr(bf.GetKey()); val != nil {
		currentValue = val
		logger.Warn("base field name %s value %s", bf.GetKey(), currentValue)
	} else if v, _ := context.Get(bf.GetKey()); v != "" {
		currentValue = []string{v}
	} else {
		currentValue = bf.DefaultValueArr.Get(context)
	}
	return currentValue
}

func (bf *BaseResolvableField[M, Context]) Validate(context *context.FieldContext[M]) (bool, []string, string) {
	value, ok := context.Data[bf.GetKey()]
	if !ok || value == nil {
		return false, nil, "Value not found"
	}
	logger.Warn("Validation")
	var passed = true
	var validationMessage string
	for _, validationFunc := range bf.ValidationRulesFn {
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
		Name:                 bf.Name,
		RequiredBool:         bf.RequiredBool,
		ValueStr:             bf.ValueStr,
		LabelStr:             bf.LabelStr,
		ColumnSpanMap:        bf.ColumnSpanMap,
		DefaultValueArr:      bf.DefaultValueArr,
		DisabledBool:         bf.DisabledBool,
		ValidationRulesFn:    bf.ValidationRulesFn,
		AttributesMap:        bf.AttributesMap,
		AfterStateHydratedFn: bf.AfterStateHydratedFn,
		AfterStateUpdatedFn:  bf.AfterStateUpdatedFn,
	}
}
