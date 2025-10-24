package components

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/traits"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/util"
)

type InputResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	TypeStr          util.Resolvable[*context.FieldContext[T], string]
	ModeStr          util.Resolvable[*context.FieldContext[T], string]
	NumericStepInt   util.Resolvable[*context.FieldContext[T], int]
	AutoCompleteBool util.Resolvable[*context.FieldContext[T], bool]
	TextStr          util.Resolvable[*context.FieldContext[T], string]
	ActionFn         util.Resolvable[*context.FieldContext[T], func()]
	DescriptionStr   util.Resolvable[*context.FieldContext[T], string]
	InlineBool       util.Resolvable[*context.FieldContext[T], bool]
	PostfixIconObj   util.Resolvable[*context.FieldContext[T], *icon.Icon]
	PrefixIconObj    util.Resolvable[*context.FieldContext[T], *icon.Icon]
}

func NewInputResolvable[T any](name string) *InputResolvable[T] {
	return &InputResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
		ActionFn: util.Resolvable[*context.FieldContext[T], func()]{StaticValue: func() {
			logger.Assert("ActionFN not implemented for InputConcrete. This is a bug. Please report it.")
		}, IsStatic: true},
		TypeStr: util.Resolvable[*context.FieldContext[T], string]{StaticValue: config.TextInputType.String(), IsStatic: true},
		ModeStr: util.Resolvable[*context.FieldContext[T], string]{StaticValue: config.NoneInputMode.String(), IsStatic: true},
	}
}

// Setters

func (ir *InputResolvable[T]) PostfixIcon(icon any) *InputResolvable[T] {
	util.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

func (ir *InputResolvable[T]) SuffixIconFn(icon func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

func (ir *InputResolvable[T]) PrefixIcon(icon any) *InputResolvable[T] {
	util.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

func (ir *InputResolvable[T]) PrefixIconFn(icon func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

func (ir *InputResolvable[T]) Email() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.EmailInputType.String())
	return ir
}

func (ir *InputResolvable[T]) Password() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.PasswordInputType.String())
	return ir
}

func (ir *InputResolvable[T]) Text() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.TextInputType.String())
	return ir
}

func (ir *InputResolvable[T]) Number() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	return ir
}

func (ir *InputResolvable[T]) NumericStep(step int) *InputResolvable[T] {
	util.SetFieldValue(&ir.NumericStepInt, step)
	return ir
}

func (ir *InputResolvable[T]) NumericStepFn(step func(ctx *context.FieldContext[T]) int) *InputResolvable[T] {
	util.SetFieldValue(&ir.NumericStepInt, step)
	return ir
}

func (ir *InputResolvable[T]) AutoComplete() *InputResolvable[T] {
	util.SetFieldValue(&ir.AutoCompleteBool, true)
	return ir
}

func (ir *InputResolvable[T]) AutoCompleteFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&ir.AutoCompleteBool, value)
	return ir
}

func (ir *InputResolvable[T]) Telephone() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.TelephoneInputType.String())
	return ir
}

func (ir *InputResolvable[T]) URL() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.URLInputType.String())
	return ir
}

func (ir *InputResolvable[T]) TypeFn(fn func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, fn)
	return ir
}

func (ir *InputResolvable[T]) ModeNone() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.NoneInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeText() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.TextInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeDecimal() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.DecimalInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeNumeric() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.NumericInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeTelephone() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.TelephoneInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeSearch() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.SearchInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeEmail() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.EmailInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeURL() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.URLInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeFn(fn func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, fn)
	return ir
}

// Copy
func (ir *InputResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*InputResolvable[T], *InputConcrete, *context.FieldContext[T]](
		ctx, resolvers.InputResolver, ir,
	)
}

func (ir *InputResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &InputResolvable[T]{
		BaseFormFieldResolvable: ir.BaseFormFieldResolvable.Copy(),
		TextStr:                 ir.TextStr,
		ActionFn:                ir.ActionFn,
		DescriptionStr:          ir.DescriptionStr,
		InlineBool:              ir.InlineBool,
		PostfixIconObj:          ir.PostfixIconObj,
		PrefixIconObj:           ir.PrefixIconObj,
		TypeStr:                 ir.TypeStr,
		ModeStr:                 ir.ModeStr,
		NumericStepInt:          ir.NumericStepInt,
		AutoCompleteBool:        ir.AutoCompleteBool,
	}
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go

func (r *InputResolvable[T]) Live() *InputResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

func (r *InputResolvable[T]) LiveFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

func (r *InputResolvable[T]) Debounce(debounce string) *InputResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceStr, debounce)
	return r
}

func (r *InputResolvable[T]) DebounceFn(debounce func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceStr, debounce)
	return r
}

func (r *InputResolvable[T]) Required() *InputResolvable[T] {
	r.RequiredBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	r.ValidationRulesFn = append(r.ValidationRulesFn, rules.Required[T]())
	return r
}

func (r *InputResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *InputResolvable[T] {
	r.ValidationRulesFn = fns
	return r
}

func (r *InputResolvable[T]) Label(label string) *InputResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

func (r *InputResolvable[T]) LabelFn(label func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

func (r *InputResolvable[T]) DefaultValue(value string) *InputResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, []string{value})
	return r
}

func (r *InputResolvable[T]) DefaultValueFn(value func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

func (r *InputResolvable[T]) Disabled() *InputResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

func (r *InputResolvable[T]) DisabledFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

func (r *InputResolvable[T]) ColumnSpanFixed(spans int) *InputResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

func (i *InputResolvable[T]) ColumnSpanFixedFn(spans func(ctx *context.FieldContext[T]) int) *InputResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *context.FieldContext[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

func (r *InputResolvable[T]) ColumnSpan(spans map[string]int) *InputResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

func (r *InputResolvable[T]) ColumnSpanFn(spans func(ctx *context.FieldContext[T]) map[string]int) *InputResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

func (r *InputResolvable[T]) ColumnSpanFull() *InputResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

func (r *InputResolvable[T]) Attributes(attributes map[string]any) *InputResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

func (r *InputResolvable[T]) AttributesFn(attributes func(ctx *context.FieldContext[T]) map[string]any) *InputResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

func (r *InputResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *InputResolvable[T] {
	r.AfterStateHydratedFn = fn
	return r
}

func (r *InputResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return r.AfterStateHydratedFn
}

func (r *InputResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *InputResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

func (r *InputResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return r.AfterStateUpdatedFn
}

func (ir *InputResolvable[T]) Inline() *InputResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

func (ir *InputResolvable[T]) InlineFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

func (ir *InputResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// END GENERATED METHODS
