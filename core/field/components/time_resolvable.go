package components

import (
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field/constants"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/types"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/view/icon"
)

type TimeResolvable[T core.Model, val types.Value] struct {
	*field.BaseFormFieldResolvable[T]
	ModeConst          util.Resolvable[*ctxPage.Field[T], config.FlatpickrMode]
	CustomConfigMap    util.Resolvable[*ctxPage.Field[T], map[string]any]
	PrefixIconObj      util.Resolvable[*ctxPage.Field[T], *icon.Icon]
	PostfixIconObj     util.Resolvable[*ctxPage.Field[T], *icon.Icon]
	DisplayFormatStr   util.Resolvable[*ctxPage.Field[T], string]
	Time24HrBool       util.Resolvable[*ctxPage.Field[T], bool]
	HasSecondsBool     util.Resolvable[*ctxPage.Field[T], bool]
	WeekNumbersBool    util.Resolvable[*ctxPage.Field[T], bool]
	HasTimeBool        util.Resolvable[*ctxPage.Field[T], bool]
	DefaultHourInt     util.Resolvable[*ctxPage.Field[T], uint]
	DefaultMinuteInt   util.Resolvable[*ctxPage.Field[T], uint]
	AllowInputBool     util.Resolvable[*ctxPage.Field[T], bool]
	HideCalendarBool   util.Resolvable[*ctxPage.Field[T], bool]
	MaxDateT           util.Resolvable[*ctxPage.Field[T], *time.Time]
	MinDateT           util.Resolvable[*ctxPage.Field[T], *time.Time]
	DisableMobileBool  util.Resolvable[*ctxPage.Field[T], bool]
	HourIncrementInt   util.Resolvable[*ctxPage.Field[T], uint]
	MinuteIncrementInt util.Resolvable[*ctxPage.Field[T], uint]
	setMode            bool
}

func NewTimeResolvable[T core.Model, Val types.Value](name string) *TimeResolvable[T, Val] {
	dtr := &TimeResolvable[T, Val]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		ModeConst:               util.Resolvable[*ctxPage.Field[T], config.FlatpickrMode]{IsStatic: true, StaticValue: constants.TimeMode},
		CustomConfigMap:         util.Resolvable[*ctxPage.Field[T], map[string]any]{IsStatic: true, StaticValue: make(map[string]any)},
		PrefixIconObj:           util.Resolvable[*ctxPage.Field[T], *icon.Icon]{IsStatic: true, StaticValue: constants.TimePrefixIcon},
	}
	return dtr
}

// Local Setters
func (i *TimeResolvable[T, Val]) Single() *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.ModeConst, config.ModeSingle)
	if !i.setMode {
		i.setMode = true
	} else {
		panic("Cannot set mode more than once")
	}
	return i
}

func (i *TimeResolvable[T, Val]) Multiple() *TimeResolvable[T, []time.Time] {
	util.SetFieldValue(&i.ModeConst, config.ModeMultiple)
	if !i.setMode {
		i.setMode = true
	} else {
		panic("Cannot set mode more than once")
	}
	return cloneTimeResolvable[T, Val, []time.Time](i)
}

func (i *TimeResolvable[T, Val]) Range() *TimeResolvable[T, []time.Time] {
	util.SetFieldValue(&i.ModeConst, config.ModeRange)
	if !i.setMode {
		i.setMode = true
	} else {
		panic("Cannot set mode more than once")
	}
	return cloneTimeResolvable[T, Val, []time.Time](i)
}

func (i *TimeResolvable[T, Val]) CustomConfig(config map[string]any) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.ModeConst, config)
	return i
}

func (i *TimeResolvable[T, Val]) CustomConfigFn(fn func(fieldContext *ctxPage.Field[T]) map[string]any) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.ModeConst, fn)
	return i
}

func (i *TimeResolvable[T, Val]) DisplayFormat(format string) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.DisplayFormatStr, format)
	return i
}

func (i *TimeResolvable[T, Val]) DisplayFormatFn(fn func(fieldContext *ctxPage.Field[T]) string) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.DisplayFormatStr, fn)
	return i
}

func (i *TimeResolvable[T, Val]) Time24Hr() *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.Time24HrBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) Time24HrFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.Time24HrBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) HideCalendar() *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.HideCalendarBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) HideCalendarFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.HideCalendarBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) DisableMobile() *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.DisableMobileBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) DisableMobileFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.DisableMobileBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) HourIncrement(increment uint) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.HourIncrementInt, increment)
	return i
}

func (i *TimeResolvable[T, Val]) HourIncrementFn(fn func(fieldContext *ctxPage.Field[T]) uint) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.HourIncrementInt, fn)
	return i
}

func (i *TimeResolvable[T, Val]) MinuteIncrement(increment uint) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.MinuteIncrementInt, increment)
	return i
}

func (i *TimeResolvable[T, Val]) MinuteIncrementFn(fn func(fieldContext *ctxPage.Field[T]) uint) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.MinuteIncrementInt, fn)
	return i
}

func (i *TimeResolvable[T, Val]) HasSeconds() *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.HasSecondsBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) HasSecondsFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.HasSecondsBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) WeekNumbers() *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.WeekNumbersBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) WeekNumbersFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.WeekNumbersBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) HasTime() *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.HasTimeBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) HasTimeFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.HasTimeBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) DefaultHour(hour uint) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.DefaultHourInt, hour)
	return i
}

func (i *TimeResolvable[T, Val]) DefaultHourFn(fn func(fieldContext *ctxPage.Field[T]) uint) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.DefaultHourInt, fn)
	return i
}

func (i *TimeResolvable[T, Val]) DefaultMinute(minute uint) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.DefaultMinuteInt, minute)
	return i
}

func (i *TimeResolvable[T, Val]) DefaultMinuteFn(fn func(fieldContext *ctxPage.Field[T]) uint) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.DefaultMinuteInt, fn)
	return i
}

func (i *TimeResolvable[T, Val]) AllowInput() *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.AllowInputBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) AllowInputFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.AllowInputBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) MaxDate(date time.Time) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.MaxDateT, &date)
	return i
}

func (i *TimeResolvable[T, Val]) MaxDateFn(fn func(fieldContext *ctxPage.Field[T]) *time.Time) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.MaxDateT, fn)
	return i
}

func (i *TimeResolvable[T, Val]) MinDate(date time.Time) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.MinDateT, &date)
	return i
}

func (i *TimeResolvable[T, Val]) MinDateFn(fn func(fieldContext *ctxPage.Field[T]) *time.Time) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.MinDateT, fn)
	return i
}

func (i *TimeResolvable[T, Val]) PrefixIcon(icon *icon.Icon) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *TimeResolvable[T, Val]) PrefixIconFn(fn func(fieldContext *ctxPage.Field[T]) *icon.Icon) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.PrefixIconObj, fn)
	return i
}

func (i *TimeResolvable[T, Val]) PostfixIcon(icon *icon.Icon) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.PostfixIconObj, icon)
	return i
}

func (i *TimeResolvable[T, Val]) PostfixIconFn(fn func(fieldContext *ctxPage.Field[T]) *icon.Icon) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.PostfixIconObj, fn)
	return i
}

// Other
func (i *TimeResolvable[T, Val]) Resolve(ctx *ctxPage.Field[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*TimeResolvable[T, Val], *TimeConcrete, *ctxPage.Field[T]](
		ctx, resolvers.TimeResolver, i,
	)
}

func (i *TimeResolvable[T, Val]) Copy() field.IFormFieldResolvable[T] {
	return cloneTimeResolvable[T, Val, Val](i)
}

func cloneTimeResolvable[T core.Model, From, To types.Value](i *TimeResolvable[T, From]) *TimeResolvable[T, To] {
	return &TimeResolvable[T, To]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		ModeConst:               i.ModeConst,
		CustomConfigMap:         i.CustomConfigMap,
		PrefixIconObj:           i.PrefixIconObj,
		PostfixIconObj:          i.PostfixIconObj,
		DisplayFormatStr:        i.DisplayFormatStr,
		Time24HrBool:            i.Time24HrBool,
		HasSecondsBool:          i.HasSecondsBool,
		WeekNumbersBool:         i.WeekNumbersBool,
		HasTimeBool:             i.HasTimeBool,
		DefaultHourInt:          i.DefaultHourInt,
		DefaultMinuteInt:        i.DefaultMinuteInt,
		AllowInputBool:          i.AllowInputBool,
		MaxDateT:                i.MaxDateT,
		MinDateT:                i.MinDateT,
		HourIncrementInt:        i.HourIncrementInt,
		MinuteIncrementInt:      i.MinuteIncrementInt,
		DisableMobileBool:       i.DisableMobileBool,
		HideCalendarBool:        i.HideCalendarBool,
		setMode:                 i.setMode,
	}
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *TimeResolvable[T, Val]) Live() *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *TimeResolvable[T, Val]) LiveFn(value func(ctx *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *TimeResolvable[T, Val]) DebounceMs(debounce uint) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *TimeResolvable[T, Val]) DebounceMsFn(debounce func(ctx *ctxPage.Field[T]) uint) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *TimeResolvable[T, Val]) Label(label string) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *TimeResolvable[T, Val]) LabelFn(label func(ctx *ctxPage.Field[T]) string) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *TimeResolvable[T, Val]) DefaultValue(value Val) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, types.ToStringArr(value))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *TimeResolvable[T, Val]) DefaultValueFn(fn func(ctx *ctxPage.Field[T]) Val) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *TimeResolvable[T, Val]) Disabled() *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *TimeResolvable[T, Val]) DisabledFn(value func(ctx *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *TimeResolvable[T, Val]) ReadOnly() *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *TimeResolvable[T, Val]) ReadOnlyFn(value func(ctx *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *TimeResolvable[T, Val]) ColumnSpanFixed(spans int) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *TimeResolvable[T, Val]) ColumnSpanFixedFn(spans func(ctx *ctxPage.Field[T]) int) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxPage.Field[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *TimeResolvable[T, Val]) ColumnSpan(spans map[string]int) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *TimeResolvable[T, Val]) ColumnSpanFn(spans func(ctx *ctxPage.Field[T]) map[string]int) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *TimeResolvable[T, Val]) ColumnSpanFull() *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *TimeResolvable[T, Val]) Attributes(attributes templ.Attributes) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *TimeResolvable[T, Val]) AttributesFn(attributes func(ctx *ctxPage.Field[T]) templ.Attributes) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeFillArr for using with single value fields like text inputs or switches.
func (r *TimeResolvable[T, Val]) MutateStateBeforeFill(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *TimeResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeValidateArr for using with single value fields like text inputs or switches.
func (r *TimeResolvable[T, Val]) MutateStateBeforeValidate(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *TimeResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a convenience wrapper for AfterStateUpdatedArr for using with single value fields like text inputs or switches.
func (r *TimeResolvable[T, Val]) AfterStateUpdated(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *TimeResolvable[T, Val] {
	r.AfterStateUpdatedFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdatedArr is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field context's ctx.Set() or
// ctx.SetArr() methods will run the updated fields AfterStateUpdated callback. This can chain infinitely (please be cautious).
func (r *TimeResolvable[T, Val]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *TimeResolvable[T, Val] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *TimeResolvable[T, Val]) Inline() *TimeResolvable[T, Val] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *TimeResolvable[T, Val]) InlineFn(value func(ctx *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *TimeResolvable[T, Val]) Hidden() *TimeResolvable[T, Val] {
	util.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *TimeResolvable[T, Val]) HiddenFn(value func(ctx *ctxPage.Field[T]) bool) *TimeResolvable[T, Val] {
	util.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

func (r *TimeResolvable[T, Val]) RequiredWith(fields ...string) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
	return r
}

func (r *TimeResolvable[T, Val]) Filled() *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Filled())
	return r
}

func (r *TimeResolvable[T, Val]) Prohibited() *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

func (r *TimeResolvable[T, Val]) Prohibits(other string) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// TODO - update with typing conversions!
func (ir *TimeResolvable[T, Val]) In(allowed ...string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

func (ir *TimeResolvable[T, Val]) NoImplicitRules() *TimeResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *TimeResolvable[T, Val]) Rules(fns ...*rules.Rule) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = fns
	return r
}

func (ir *TimeResolvable[T, Val]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *TimeResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

func (r *TimeResolvable[T, Val]) RequiredIf(field, equals string) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
	return r
}

func (ir *TimeResolvable[T, Val]) Same(other string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

func (ir *TimeResolvable[T, Val]) CustomRules(rs ...rules.CustomValidationCallback[T]) *TimeResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.Custom[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *TimeResolvable[T, Val]) Required() *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (ir *TimeResolvable[T, Val]) DateBefore(max time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBefore(max))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateBeforeOrEqual(max time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBeforeOrEqual(max))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateEquals(exact time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateEquals(exact))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateAfter(min time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfter(min))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateAfterOrEqual(min time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfterOrEqual(min))
	return ir
}

// END GENERATED METHODS

func (r *TimeResolvable[T, Val]) Filled() *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Filled())
	return r
}

func (r *TimeResolvable[T, Val]) Prohibits(other string) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

func (ir *TimeResolvable[T, Val]) Same(other string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

func (ir *TimeResolvable[T, Val]) NoImplicitRules() *TimeResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

func (ir *TimeResolvable[T, Val]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *TimeResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

func (r *TimeResolvable[T, Val]) RequiredIf(field, equals string) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
	return r
}

func (r *TimeResolvable[T, Val]) RequiredWith(fields ...string) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
	return r
}

func (r *TimeResolvable[T, Val]) Prohibited() *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

// TODO - update with typing conversions!
func (ir *TimeResolvable[T, Val]) In(allowed ...string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *TimeResolvable[T, Val]) Rules(fns ...*rules.Rule) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = fns
	return r
}

func (ir *TimeResolvable[T, Val]) CustomRules(rs ...rules.CustomValidationCallback[T]) *TimeResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.Custom[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *TimeResolvable[T, Val]) Required() *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (ir *TimeResolvable[T, Val]) DateAfterOrEqual(min time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfterOrEqual(min))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateBefore(max time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBefore(max))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateBeforeOrEqual(max time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBeforeOrEqual(max))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateEquals(exact time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateEquals(exact))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateAfter(min time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfter(min))
	return ir
}

// END GENERATED METHODS
