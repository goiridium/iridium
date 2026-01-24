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
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/view/icon"
)

type TimeResolvable[T core.Model] struct {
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
}

func NewTimeResolvable[T core.Model](name string) *TimeResolvable[T] {
	dtr := &TimeResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		ModeConst:               util.Resolvable[*ctxPage.Field[T], config.FlatpickrMode]{IsStatic: true, StaticValue: constants.TimeMode},
		CustomConfigMap:         util.Resolvable[*ctxPage.Field[T], map[string]any]{IsStatic: true, StaticValue: make(map[string]any)},
		PrefixIconObj:           util.Resolvable[*ctxPage.Field[T], *icon.Icon]{IsStatic: true, StaticValue: constants.TimePrefixIcon},
	}
	return dtr
}

// Local Setters
func (i *TimeResolvable[T]) Single() *TimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, config.ModeSingle)
	return i
}

func (i *TimeResolvable[T]) Multiple() *TimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, config.ModeMultiple)
	return i
}

func (i *TimeResolvable[T]) Range() *TimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, config.ModeRange)
	return i
}

func (i *TimeResolvable[T]) Mode(mode config.FlatpickrMode) *TimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, mode)
	return i
}

func (i *TimeResolvable[T]) ModeFn(fn func(fieldContext *ctxPage.Field[T]) config.FlatpickrMode) *TimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, fn)
	return i
}

func (i *TimeResolvable[T]) CustomConfig(config map[string]any) *TimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, config)
	return i
}

func (i *TimeResolvable[T]) CustomConfigFn(fn func(fieldContext *ctxPage.Field[T]) map[string]any) *TimeResolvable[T] {
	util.SetFieldValue(&i.ModeConst, fn)
	return i
}

func (i *TimeResolvable[T]) DisplayFormat(format string) *TimeResolvable[T] {
	util.SetFieldValue(&i.DisplayFormatStr, format)
	return i
}

func (i *TimeResolvable[T]) DisplayFormatFn(fn func(fieldContext *ctxPage.Field[T]) string) *TimeResolvable[T] {
	util.SetFieldValue(&i.DisplayFormatStr, fn)
	return i
}

func (i *TimeResolvable[T]) Time24Hr() *TimeResolvable[T] {
	util.SetFieldValue(&i.Time24HrBool, true)
	return i
}

func (i *TimeResolvable[T]) Time24HrFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&i.Time24HrBool, fn)
	return i
}

func (i *TimeResolvable[T]) HideCalendar() *TimeResolvable[T] {
	util.SetFieldValue(&i.HideCalendarBool, true)
	return i
}

func (i *TimeResolvable[T]) HideCalendarFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&i.HideCalendarBool, fn)
	return i
}

func (i *TimeResolvable[T]) DisableMobile() *TimeResolvable[T] {
	util.SetFieldValue(&i.DisableMobileBool, true)
	return i
}

func (i *TimeResolvable[T]) DisableMobileFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&i.DisableMobileBool, fn)
	return i
}

func (i *TimeResolvable[T]) HourIncrement(increment uint) *TimeResolvable[T] {
	util.SetFieldValue(&i.HourIncrementInt, increment)
	return i
}

func (i *TimeResolvable[T]) HourIncrementFn(fn func(fieldContext *ctxPage.Field[T]) uint) *TimeResolvable[T] {
	util.SetFieldValue(&i.HourIncrementInt, fn)
	return i
}

func (i *TimeResolvable[T]) MinuteIncrement(increment uint) *TimeResolvable[T] {
	util.SetFieldValue(&i.MinuteIncrementInt, increment)
	return i
}

func (i *TimeResolvable[T]) MinuteIncrementFn(fn func(fieldContext *ctxPage.Field[T]) uint) *TimeResolvable[T] {
	util.SetFieldValue(&i.MinuteIncrementInt, fn)
	return i
}

func (i *TimeResolvable[T]) HasSeconds() *TimeResolvable[T] {
	util.SetFieldValue(&i.HasSecondsBool, true)
	return i
}

func (i *TimeResolvable[T]) HasSecondsFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&i.HasSecondsBool, fn)
	return i
}

func (i *TimeResolvable[T]) WeekNumbers() *TimeResolvable[T] {
	util.SetFieldValue(&i.WeekNumbersBool, true)
	return i
}

func (i *TimeResolvable[T]) WeekNumbersFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&i.WeekNumbersBool, fn)
	return i
}

func (i *TimeResolvable[T]) HasTime() *TimeResolvable[T] {
	util.SetFieldValue(&i.HasTimeBool, true)
	return i
}

func (i *TimeResolvable[T]) HasTimeFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&i.HasTimeBool, fn)
	return i
}

func (i *TimeResolvable[T]) DefaultHour(hour uint) *TimeResolvable[T] {
	util.SetFieldValue(&i.DefaultHourInt, hour)
	return i
}

func (i *TimeResolvable[T]) DefaultHourFn(fn func(fieldContext *ctxPage.Field[T]) uint) *TimeResolvable[T] {
	util.SetFieldValue(&i.DefaultHourInt, fn)
	return i
}

func (i *TimeResolvable[T]) DefaultMinute(minute uint) *TimeResolvable[T] {
	util.SetFieldValue(&i.DefaultMinuteInt, minute)
	return i
}

func (i *TimeResolvable[T]) DefaultMinuteFn(fn func(fieldContext *ctxPage.Field[T]) uint) *TimeResolvable[T] {
	util.SetFieldValue(&i.DefaultMinuteInt, fn)
	return i
}

func (i *TimeResolvable[T]) AllowInput() *TimeResolvable[T] {
	util.SetFieldValue(&i.AllowInputBool, true)
	return i
}

func (i *TimeResolvable[T]) AllowInputFn(fn func(fieldContext *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&i.AllowInputBool, fn)
	return i
}

func (i *TimeResolvable[T]) MaxDate(date time.Time) *TimeResolvable[T] {
	util.SetFieldValue(&i.MaxDateT, &date)
	return i
}

func (i *TimeResolvable[T]) MaxDateFn(fn func(fieldContext *ctxPage.Field[T]) *time.Time) *TimeResolvable[T] {
	util.SetFieldValue(&i.MaxDateT, fn)
	return i
}

func (i *TimeResolvable[T]) MinDate(date time.Time) *TimeResolvable[T] {
	util.SetFieldValue(&i.MinDateT, &date)
	return i
}

func (i *TimeResolvable[T]) MinDateFn(fn func(fieldContext *ctxPage.Field[T]) *time.Time) *TimeResolvable[T] {
	util.SetFieldValue(&i.MinDateT, fn)
	return i
}

func (i *TimeResolvable[T]) PrefixIcon(icon *icon.Icon) *TimeResolvable[T] {
	util.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *TimeResolvable[T]) PrefixIconFn(fn func(fieldContext *ctxPage.Field[T]) *icon.Icon) *TimeResolvable[T] {
	util.SetFieldValue(&i.PrefixIconObj, fn)
	return i
}

func (i *TimeResolvable[T]) PostfixIcon(icon *icon.Icon) *TimeResolvable[T] {
	util.SetFieldValue(&i.PostfixIconObj, icon)
	return i
}

func (i *TimeResolvable[T]) PostfixIconFn(fn func(fieldContext *ctxPage.Field[T]) *icon.Icon) *TimeResolvable[T] {
	util.SetFieldValue(&i.PostfixIconObj, fn)
	return i
}

// Other
func (i *TimeResolvable[T]) Resolve(ctx *ctxPage.Field[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*TimeResolvable[T], *TimeConcrete, *ctxPage.Field[T]](
		ctx, resolvers.TimeResolver, i,
	)
}

func (i *TimeResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &TimeResolvable[T]{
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
	}
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *TimeResolvable[T]) Live() *TimeResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *TimeResolvable[T]) LiveFn(value func(ctx *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *TimeResolvable[T]) DebounceMs(debounce uint) *TimeResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *TimeResolvable[T]) DebounceMsFn(debounce func(ctx *ctxPage.Field[T]) uint) *TimeResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *TimeResolvable[T]) Label(label string) *TimeResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *TimeResolvable[T]) LabelFn(label func(ctx *ctxPage.Field[T]) string) *TimeResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *TimeResolvable[T]) DefaultValue(value string) *TimeResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, []string{value})
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *TimeResolvable[T]) DefaultValueFn(value func(ctx *ctxPage.Field[T]) string) *TimeResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, func(ctx *ctxPage.Field[T]) []string {
		return []string{value(ctx)}
	})
	return r
}

// DefaultArrValue allows you to set a default value for your field. This is for multi-value fields like checkboxes and selects.
func (r *TimeResolvable[T]) DefaultArrValue(value []string) *TimeResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

// DefaultArrValueFn is a callback wrapper for DefaultArrValue
func (r *TimeResolvable[T]) DefaultArrValueFn(value func(ctx *ctxPage.Field[T]) []string) *TimeResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *TimeResolvable[T]) Disabled() *TimeResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *TimeResolvable[T]) DisabledFn(value func(ctx *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *TimeResolvable[T]) ReadOnly() *TimeResolvable[T] {
	util.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *TimeResolvable[T]) ReadOnlyFn(value func(ctx *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *TimeResolvable[T]) ColumnSpanFixed(spans int) *TimeResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *TimeResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxPage.Field[T]) int) *TimeResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxPage.Field[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *TimeResolvable[T]) ColumnSpan(spans map[string]int) *TimeResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *TimeResolvable[T]) ColumnSpanFn(spans func(ctx *ctxPage.Field[T]) map[string]int) *TimeResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *TimeResolvable[T]) ColumnSpanFull() *TimeResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *TimeResolvable[T]) Attributes(attributes templ.Attributes) *TimeResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *TimeResolvable[T]) AttributesFn(attributes func(ctx *ctxPage.Field[T]) templ.Attributes) *TimeResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeFillArr for using with single value fields like text inputs or switches.
func (r *TimeResolvable[T]) MutateStateBeforeFill(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *TimeResolvable[T] {
	r.MutateStateBeforeFillFn = fieldUtil.LiftFirstString(fn)
	return r
}

// MutateStateBeforeFillArr is a callback that allows you to change your fields value before it is filled from the current request.
func (r *TimeResolvable[T]) MutateStateBeforeFillArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *TimeResolvable[T] {
	r.MutateStateBeforeFillFn = fn
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeValidateArr for using with single value fields like text inputs or switches.
func (r *TimeResolvable[T]) MutateStateBeforeValidate(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *TimeResolvable[T] {
	r.MutateStateBeforeValidateFn = fieldUtil.LiftFirstString(fn)
	return r
}

// MutateStateBeforeValidateArr is a callback that allows you to change your fields value before it is validated.
func (r *TimeResolvable[T]) MutateStateBeforeValidateArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *TimeResolvable[T] {
	r.MutateStateBeforeValidateFn = fn
	return r
}

// AfterStateUpdated is a convenience wrapper for AfterStateUpdatedArr for using with single value fields like text inputs or switches.
func (r *TimeResolvable[T]) AfterStateUpdated(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *TimeResolvable[T] {
	r.AfterStateUpdatedFn = fieldUtil.LiftFirstString(fn)
	return r
}

// AfterStateUpdatedArr is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field context's ctx.Set() or
// ctx.SetArr() methods will run the updated fields AfterStateUpdated callback. This can chain infinitely (please be cautious).
func (r *TimeResolvable[T]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *TimeResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *TimeResolvable[T]) Inline() *TimeResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *TimeResolvable[T]) InlineFn(value func(ctx *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *TimeResolvable[T]) Hidden() *TimeResolvable[T] {
	util.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *TimeResolvable[T]) HiddenFn(value func(ctx *ctxPage.Field[T]) bool) *TimeResolvable[T] {
	util.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *TimeResolvable[T]) Rules(fns ...*rules.Rule) *TimeResolvable[T] {
	r.ValidationRulesArr = fns
	return r
}

func (ir *TimeResolvable[T]) CustomRules(rs ...rules.CustomValidationCallback[T]) *TimeResolvable[T] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.Custom[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}
func (ir *TimeResolvable[T]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *TimeResolvable[T] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *TimeResolvable[T]) Required() *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (r *TimeResolvable[T]) RequiredIf(field, equals string) *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
	return r
}

func (r *TimeResolvable[T]) RequiredWith(fields ...string) *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
	return r
}

func (r *TimeResolvable[T]) Filled() *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Filled())
	return r
}

func (r *TimeResolvable[T]) Prohibited() *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

func (r *TimeResolvable[T]) Prohibits(other string) *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

func (ir *TimeResolvable[T]) ArrayContains(needle string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}
func (ir *TimeResolvable[T]) ArrayDoesntContain(needle string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}
func (ir *TimeResolvable[T]) ArrayDistinct() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}
func (ir *TimeResolvable[T]) ArrayMinCount(min int) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}
func (ir *TimeResolvable[T]) ArrayMaxCount(max int) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}
func (ir *TimeResolvable[T]) ArrayCountBetween(min, max int) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

func (ir *TimeResolvable[T]) Accepted() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Accepted())
	return ir
}
func (ir *TimeResolvable[T]) AcceptedIf(field string, equals string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIf(field, equals))
	return ir
}
func (ir *TimeResolvable[T]) Boolean() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Boolean())
	return ir
}
func (ir *TimeResolvable[T]) Declined() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Declined())
	return ir
}
func (ir *TimeResolvable[T]) DeclinedIf(field string, equals string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIf(field, equals))
	return ir
}

func (ir *TimeResolvable[T]) DateAfter(min time.Time) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfter(min))
	return ir
}
func (ir *TimeResolvable[T]) DateAfterOrEqual(min time.Time) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfterOrEqual(min))
	return ir
}
func (ir *TimeResolvable[T]) DateBefore(max time.Time) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBefore(max))
	return ir
}
func (ir *TimeResolvable[T]) DateBeforeOrEqual(max time.Time) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBeforeOrEqual(max))
	return ir
}
func (ir *TimeResolvable[T]) DateEquals(exact time.Time) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateEquals(exact))
	return ir
}

func (ir *TimeResolvable[T]) Numeric() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}
func (ir *TimeResolvable[T]) Decimals(maxPlaces int) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}
func (ir *TimeResolvable[T]) Integer() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Integer())
	return ir
}
func (ir *TimeResolvable[T]) NumberBetween(min, max float64) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}
func (ir *TimeResolvable[T]) Digits(length int) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}
func (ir *TimeResolvable[T]) EqualsInteger(target int64) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}
func (ir *TimeResolvable[T]) Equals(target float64, epsilon ...float64) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}
func (ir *TimeResolvable[T]) GreaterThan(target float64) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}
func (ir *TimeResolvable[T]) GreaterThanOrEqual(target float64, epsilon ...float64) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}
func (ir *TimeResolvable[T]) LessThan(target float64) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}
func (ir *TimeResolvable[T]) LessThanOrEqual(target float64, epsilon ...float64) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

func (ir *TimeResolvable[T]) Alpha() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}
func (ir *TimeResolvable[T]) AlphaNumeric() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}
func (ir *TimeResolvable[T]) AlphaDash() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}
func (ir *TimeResolvable[T]) Ascii() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}
func (ir *TimeResolvable[T]) DoesntEndWith(suffixes ...string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}
func (ir *TimeResolvable[T]) EndsWith(suffixes ...string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}
func (ir *TimeResolvable[T]) Lowercase() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}
func (ir *TimeResolvable[T]) Uppercase() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}
func (ir *TimeResolvable[T]) Same(other string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}
func (ir *TimeResolvable[T]) StartsWith(prefixes ...string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}
func (ir *TimeResolvable[T]) Email() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Email())
	return ir
}
func (ir *TimeResolvable[T]) In(allowed ...string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}
func (ir *TimeResolvable[T]) IPAddress() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}
func (ir *TimeResolvable[T]) Json() *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Json())
	return ir
}

func (ir *TimeResolvable[T]) NoImplicitRules() *TimeResolvable[T] {
	ir.ImplicitRulesBool = false
	return ir
}

// END GENERATED METHODS
