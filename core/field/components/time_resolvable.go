package components

import (
	"fmt"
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
	"github.com/iridiumgo/iridium/core/logger"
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
}

func NewTimeResolvable[T core.Model](name string) *TimeResolvable[T, time.Time] {
	dtr := &TimeResolvable[T, time.Time]{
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
	return i
}

func (i *TimeResolvable[T, Val]) Multiple() *TimeResolvable[T, []time.Time] {
	util.SetFieldValue(&i.ModeConst, config.ModeMultiple)
	return cloneTimeResolvable[T, Val, []time.Time](i)
}

func (i *TimeResolvable[T, Val]) Range() *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.ModeConst, config.ModeRange)
	return i
}

func (i *TimeResolvable[T, Val]) Mode(mode config.FlatpickrMode) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.ModeConst, mode)
	return i
}

func (i *TimeResolvable[T, Val]) ModeFn(fn func(fieldContext *ctxPage.Field[T]) config.FlatpickrMode) *TimeResolvable[T, Val] {
	util.SetFieldValue(&i.ModeConst, fn)
	return i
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
	logger.Debug("%v", types.Flatten(value))
	x := types.Flatten(value)
	util.SetFieldValue(&r.DefaultValueArr, x)
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *TimeResolvable[T, Val]) DefaultValueFn(value func(ctx *ctxPage.Field[T]) string) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, func(ctx *ctxPage.Field[T]) []string {
		return []string{value(ctx)}
	})
	return r
}

// DefaultArrValue allows you to set a default value for your field. This is for multi-value fields like checkboxes and selects.
func (r *TimeResolvable[T, Val]) DefaultArrValue(value []time.Time) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, types.ToStringArr(value))
	return r
}

// DefaultArrValueFn is a callback wrapper for DefaultArrValue
func (r *TimeResolvable[T, Val]) DefaultArrValueFn(value func(ctx *ctxPage.Field[T]) []string) *TimeResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, value)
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
func (r *TimeResolvable[T, Val]) MutateStateBeforeFill(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *TimeResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fieldUtil.LiftFirstString(fn)
	return r
}

// MutateStateBeforeFillArr is a callback that allows you to change your fields value before it is filled from the current request.
func (r *TimeResolvable[T, Val]) MutateStateBeforeFillArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *TimeResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fn
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeValidateArr for using with single value fields like text inputs or switches.
func (r *TimeResolvable[T, Val]) MutateStateBeforeValidate(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *TimeResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fieldUtil.LiftFirstString(fn)
	return r
}

// MutateStateBeforeValidateArr is a callback that allows you to change your fields value before it is validated.
func (r *TimeResolvable[T, Val]) MutateStateBeforeValidateArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *TimeResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fn
	return r
}

// AfterStateUpdated is a convenience wrapper for AfterStateUpdatedArr for using with single value fields like text inputs or switches.
func (r *TimeResolvable[T, Val]) AfterStateUpdated(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *TimeResolvable[T, Val] {
	r.AfterStateUpdatedFn = func(state []string, ctx *ctxPage.Field[T]) ([]string, error) {
		// 1. Convert internal []string -> User's Typed Val
		// We use the Parse method we just created.
		typedInput, err := types.Parse[Val](state)
		if err != nil {
			return nil, fmt.Errorf("failed to parse state: %w", err)
		}

		// 2. Call the user's typed function
		typedOutput, err := fn(typedInput, ctx)
		if err != nil {
			return nil, err
		}

		// 3. Convert User's Typed Val -> internal []string
		// We use the ToStringArr method to serialize it back.
		return types.ToStringArr(typedOutput), nil
	}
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
func (ir *TimeResolvable[T, Val]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *TimeResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *TimeResolvable[T, Val]) Required() *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (r *TimeResolvable[T, Val]) RequiredIf(field, equals string) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
	return r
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

func (ir *TimeResolvable[T, Val]) ArrayContains(needle string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}
func (ir *TimeResolvable[T, Val]) ArrayDoesntContain(needle string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}
func (ir *TimeResolvable[T, Val]) ArrayDistinct() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}
func (ir *TimeResolvable[T, Val]) ArrayMinCount(min int) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}
func (ir *TimeResolvable[T, Val]) ArrayMaxCount(max int) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}
func (ir *TimeResolvable[T, Val]) ArrayCountBetween(min, max int) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

func (ir *TimeResolvable[T, Val]) Accepted() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Accepted())
	return ir
}
func (ir *TimeResolvable[T, Val]) AcceptedIf(field string, equals string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIf(field, equals))
	return ir
}
func (ir *TimeResolvable[T, Val]) Boolean() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Boolean())
	return ir
}
func (ir *TimeResolvable[T, Val]) Declined() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Declined())
	return ir
}
func (ir *TimeResolvable[T, Val]) DeclinedIf(field string, equals string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIf(field, equals))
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

func (ir *TimeResolvable[T, Val]) Numeric() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}
func (ir *TimeResolvable[T, Val]) Decimals(maxPlaces int) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}
func (ir *TimeResolvable[T, Val]) Integer() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Integer())
	return ir
}
func (ir *TimeResolvable[T, Val]) NumberBetween(min, max float64) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}
func (ir *TimeResolvable[T, Val]) Digits(length int) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}
func (ir *TimeResolvable[T, Val]) EqualsInteger(target int64) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}
func (ir *TimeResolvable[T, Val]) Equals(target float64, epsilon ...float64) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}
func (ir *TimeResolvable[T, Val]) GreaterThan(target float64) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}
func (ir *TimeResolvable[T, Val]) GreaterThanOrEqual(target float64, epsilon ...float64) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}
func (ir *TimeResolvable[T, Val]) LessThan(target float64) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}
func (ir *TimeResolvable[T, Val]) LessThanOrEqual(target float64, epsilon ...float64) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

func (ir *TimeResolvable[T, Val]) Alpha() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}
func (ir *TimeResolvable[T, Val]) AlphaNumeric() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}
func (ir *TimeResolvable[T, Val]) AlphaDash() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}
func (ir *TimeResolvable[T, Val]) Ascii() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}
func (ir *TimeResolvable[T, Val]) DoesntEndWith(suffixes ...string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}
func (ir *TimeResolvable[T, Val]) EndsWith(suffixes ...string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}
func (ir *TimeResolvable[T, Val]) Lowercase() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}
func (ir *TimeResolvable[T, Val]) Uppercase() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}
func (ir *TimeResolvable[T, Val]) Same(other string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}
func (ir *TimeResolvable[T, Val]) StartsWith(prefixes ...string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}
func (ir *TimeResolvable[T, Val]) Email() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Email())
	return ir
}
func (ir *TimeResolvable[T, Val]) In(allowed ...string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}
func (ir *TimeResolvable[T, Val]) IPAddress() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}
func (ir *TimeResolvable[T, Val]) Json() *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Json())
	return ir
}

func (ir *TimeResolvable[T, Val]) NoImplicitRules() *TimeResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

// END GENERATED METHODS
