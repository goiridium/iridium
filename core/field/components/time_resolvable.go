package components

import (
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field/constants"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/core/types"
)

// TimeResolvable is the date / date-time / range picker, backed by
// flatpickr on the front-end.  Pick the mode by calling exactly one of
// Single() / Multiple() / Range() — the default is Single.
//
// The Val type parameter shifts depending on mode: Single hands callbacks
// a time.Time, while Multiple and Range hand them a []time.Time.  This
// keeps AfterStateUpdated etc. type-safe to whatever mode the field is
// in, but means that calling .Multiple() / .Range() returns a fresh
// resolvable with a different Val parameter — so chain them BEFORE
// the mode-typed setters or capture the returned value.
type TimeResolvable[T core.Model, val types.Value] struct {
	*field.BaseFormFieldResolvable[T]
	ModeConst          tools.Resolvable[*ctxForm.Field[T], config.FlatpickrMode]
	CustomConfigMap    tools.Resolvable[*ctxForm.Field[T], map[string]any]
	PrefixIconObj      tools.Resolvable[*ctxForm.Field[T], *icon.Icon]
	PostfixIconObj     tools.Resolvable[*ctxForm.Field[T], *icon.Icon]
	DisplayFormatStr   tools.Resolvable[*ctxForm.Field[T], string]
	Time24HrBool       tools.Resolvable[*ctxForm.Field[T], bool]
	HasSecondsBool     tools.Resolvable[*ctxForm.Field[T], bool]
	WeekNumbersBool    tools.Resolvable[*ctxForm.Field[T], bool]
	HasTimeBool        tools.Resolvable[*ctxForm.Field[T], bool]
	DefaultHourInt     tools.Resolvable[*ctxForm.Field[T], uint]
	DefaultMinuteInt   tools.Resolvable[*ctxForm.Field[T], uint]
	AllowInputBool     tools.Resolvable[*ctxForm.Field[T], bool]
	HideCalendarBool   tools.Resolvable[*ctxForm.Field[T], bool]
	MaxDateT           tools.Resolvable[*ctxForm.Field[T], *time.Time]
	MinDateT           tools.Resolvable[*ctxForm.Field[T], *time.Time]
	DisableMobileBool  tools.Resolvable[*ctxForm.Field[T], bool]
	HourIncrementInt   tools.Resolvable[*ctxForm.Field[T], uint]
	MinuteIncrementInt tools.Resolvable[*ctxForm.Field[T], uint]
	setMode            bool
}

func NewTimeResolvable[T core.Model, Val types.Value](name string) *TimeResolvable[T, Val] {
	dtr := &TimeResolvable[T, Val]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		ModeConst:               tools.Resolvable[*ctxForm.Field[T], config.FlatpickrMode]{IsStatic: true, StaticValue: constants.TimeMode},
		CustomConfigMap:         tools.Resolvable[*ctxForm.Field[T], map[string]any]{IsStatic: true, StaticValue: make(map[string]any)},
		PrefixIconObj:           tools.Resolvable[*ctxForm.Field[T], *icon.Icon]{IsStatic: true, StaticValue: constants.TimePrefixIcon},
	}
	return dtr
}

// ---------- Mode setters ----------
//
// Exactly one of Single / Multiple / Range may be called per field.
// Calling more than one panics — the modes are mutually exclusive and
// silently picking a winner would hide bugs.

// Single (the default) is a one-date picker.  Callbacks receive a
// time.Time.  No need to call this explicitly unless you want to be
// explicit about intent — newly-constructed fields are already Single.
func (i *TimeResolvable[T, Val]) Single() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.ModeConst, config.ModeSingle)
	if !i.setMode {
		i.setMode = true
	} else {
		panic("Cannot set mode more than once")
	}
	return i
}

// Multiple lets the user pick any number of discrete dates.  The
// returned resolvable is re-typed to []time.Time — chain further
// setters off the return value, not the original.
func (i *TimeResolvable[T, Val]) Multiple() *TimeResolvable[T, []time.Time] {
	tools.SetFieldValue(&i.ModeConst, config.ModeMultiple)
	if !i.setMode {
		i.setMode = true
	} else {
		panic("Cannot set mode more than once")
	}
	return cloneTimeResolvable[T, Val, []time.Time](i)
}

// Range lets the user pick a contiguous from-to range.  Like Multiple,
// the returned resolvable is re-typed to []time.Time — the slice will
// always have length 2 (start, end) once the user has picked both
// dates.
func (i *TimeResolvable[T, Val]) Range() *TimeResolvable[T, []time.Time] {
	tools.SetFieldValue(&i.ModeConst, config.ModeRange)
	if !i.setMode {
		i.setMode = true
	} else {
		panic("Cannot set mode more than once")
	}
	return cloneTimeResolvable[T, Val, []time.Time](i)
}

func (i *TimeResolvable[T, Val]) CustomConfig(config map[string]any) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.ModeConst, config)
	return i
}

func (i *TimeResolvable[T, Val]) CustomConfigFn(fn func(fieldContext *ctxForm.Field[T]) map[string]any) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.ModeConst, fn)
	return i
}

func (i *TimeResolvable[T, Val]) DisplayFormat(format string) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.DisplayFormatStr, format)
	return i
}

func (i *TimeResolvable[T, Val]) DisplayFormatFn(fn func(fieldContext *ctxForm.Field[T]) string) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.DisplayFormatStr, fn)
	return i
}

func (i *TimeResolvable[T, Val]) Time24Hr() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.Time24HrBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) Time24HrFn(fn func(fieldContext *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.Time24HrBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) HideCalendar() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.HideCalendarBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) HideCalendarFn(fn func(fieldContext *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.HideCalendarBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) DisableMobile() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.DisableMobileBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) DisableMobileFn(fn func(fieldContext *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.DisableMobileBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) HourIncrement(increment uint) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.HourIncrementInt, increment)
	return i
}

func (i *TimeResolvable[T, Val]) HourIncrementFn(fn func(fieldContext *ctxForm.Field[T]) uint) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.HourIncrementInt, fn)
	return i
}

func (i *TimeResolvable[T, Val]) MinuteIncrement(increment uint) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.MinuteIncrementInt, increment)
	return i
}

func (i *TimeResolvable[T, Val]) MinuteIncrementFn(fn func(fieldContext *ctxForm.Field[T]) uint) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.MinuteIncrementInt, fn)
	return i
}

func (i *TimeResolvable[T, Val]) HasSeconds() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.HasSecondsBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) HasSecondsFn(fn func(fieldContext *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.HasSecondsBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) WeekNumbers() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.WeekNumbersBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) WeekNumbersFn(fn func(fieldContext *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.WeekNumbersBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) HasTime() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.HasTimeBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) HasTimeFn(fn func(fieldContext *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.HasTimeBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) DefaultHour(hour uint) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.DefaultHourInt, hour)
	return i
}

func (i *TimeResolvable[T, Val]) DefaultHourFn(fn func(fieldContext *ctxForm.Field[T]) uint) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.DefaultHourInt, fn)
	return i
}

func (i *TimeResolvable[T, Val]) DefaultMinute(minute uint) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.DefaultMinuteInt, minute)
	return i
}

func (i *TimeResolvable[T, Val]) DefaultMinuteFn(fn func(fieldContext *ctxForm.Field[T]) uint) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.DefaultMinuteInt, fn)
	return i
}

func (i *TimeResolvable[T, Val]) AllowInput() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.AllowInputBool, true)
	return i
}

func (i *TimeResolvable[T, Val]) AllowInputFn(fn func(fieldContext *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.AllowInputBool, fn)
	return i
}

func (i *TimeResolvable[T, Val]) MaxDate(date time.Time) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.MaxDateT, &date)
	return i
}

func (i *TimeResolvable[T, Val]) MaxDateFn(fn func(fieldContext *ctxForm.Field[T]) *time.Time) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.MaxDateT, fn)
	return i
}

func (i *TimeResolvable[T, Val]) MinDate(date time.Time) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.MinDateT, &date)
	return i
}

func (i *TimeResolvable[T, Val]) MinDateFn(fn func(fieldContext *ctxForm.Field[T]) *time.Time) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.MinDateT, fn)
	return i
}

func (i *TimeResolvable[T, Val]) PrefixIcon(icon *icon.Icon) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *TimeResolvable[T, Val]) PrefixIconFn(fn func(fieldContext *ctxForm.Field[T]) *icon.Icon) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.PrefixIconObj, fn)
	return i
}

func (i *TimeResolvable[T, Val]) PostfixIcon(icon *icon.Icon) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.PostfixIconObj, icon)
	return i
}

func (i *TimeResolvable[T, Val]) PostfixIconFn(fn func(fieldContext *ctxForm.Field[T]) *icon.Icon) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.PostfixIconObj, fn)
	return i
}

// Other
func (i *TimeResolvable[T, Val]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	return bootstrap.MustResolveConcreteWithContext[*TimeResolvable[T, Val], *TimeConcrete, *ctxForm.Field[T]](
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

func (r *TimeResolvable[T, Val]) Relationship(relation field.Relationship) *TimeResolvable[T, Val] {
	r.RelationshipObj = relation
	return r
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *TimeResolvable[T, Val]) Live() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *TimeResolvable[T, Val]) LiveFn(value func(ctx *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *TimeResolvable[T, Val]) DebounceMs(debounce uint) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *TimeResolvable[T, Val]) DebounceMsFn(debounce func(ctx *ctxForm.Field[T]) uint) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *TimeResolvable[T, Val]) Label(label string) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *TimeResolvable[T, Val]) LabelFn(label func(ctx *ctxForm.Field[T]) string) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// Tooltip is a method to set the tooltip for a particular field
func (r *TimeResolvable[T, Val]) Tooltip(tip string) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.TooltipStr, tip)
	return r
}

// TooltipFn is a callback alias for Tooltip
func (r *TimeResolvable[T, Val]) TooltipFn(fn func(ctx *ctxForm.Field[T]) string) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.TooltipStr, fn)
	return r
}

// Description is a method to set the description for a particular field
func (r *TimeResolvable[T, Val]) Description(description string) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.DescriptionStr, description)
	return r
}

// DescriptionFn is a callback alias for Description
func (r *TimeResolvable[T, Val]) DescriptionFn(fn func(ctx *ctxForm.Field[T]) string) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.DescriptionStr, fn)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *TimeResolvable[T, Val]) DefaultValue(value Val) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.DefaultValueArr, types.ToStringArr(value))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *TimeResolvable[T, Val]) DefaultValueFn(fn func(ctx *ctxForm.Field[T]) Val) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *TimeResolvable[T, Val]) Disabled() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *TimeResolvable[T, Val]) DisabledFn(value func(ctx *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *TimeResolvable[T, Val]) ReadOnly() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *TimeResolvable[T, Val]) ReadOnlyFn(value func(ctx *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *TimeResolvable[T, Val]) ColumnSpanFixed(spans int) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *TimeResolvable[T, Val]) ColumnSpanFixedFn(spans func(ctx *ctxForm.Field[T]) int) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxForm.Field[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *TimeResolvable[T, Val]) ColumnSpan(spans map[string]int) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *TimeResolvable[T, Val]) ColumnSpanFn(spans func(ctx *ctxForm.Field[T]) map[string]int) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *TimeResolvable[T, Val]) ColumnSpanFull() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *TimeResolvable[T, Val]) Attributes(attributes templ.Attributes) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *TimeResolvable[T, Val]) AttributesFn(attributes func(ctx *ctxForm.Field[T]) templ.Attributes) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeValidate allows you to modify the field's state on inital form load.
func (r *TimeResolvable[T, Val]) MutateStateBeforeFill(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *TimeResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fieldUtil.FieldStateTypeConverter(fn, false)
	return r
}

// MutateStateBeforeValidate allows you to modify the field's state prior to running validation Rules.
func (r *TimeResolvable[T, Val]) MutateStateBeforeValidate(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *TimeResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fieldUtil.FieldStateTypeConverter(fn, false)
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field 'Set'
// method will run the updated fields AfterStateUpdated callback.
func (r *TimeResolvable[T, Val]) AfterStateUpdated(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error), skipEmptyValues ...bool) *TimeResolvable[T, Val] {
	r.AfterStateUpdatedFn = fieldUtil.FieldStateTypeConverter(fn, skipEmptyValues...)
	return r
}

// AfterStateUpdatedArr functions the same as AfterStateUpdated it does NO type casting on your behalf. You handle the underlying
// value of the field directly.
func (r *TimeResolvable[T, Val]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)) *TimeResolvable[T, Val] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *TimeResolvable[T, Val]) Inline() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *TimeResolvable[T, Val]) InlineFn(value func(ctx *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (ir *TimeResolvable[T, Val]) Hidden() *TimeResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *TimeResolvable[T, Val]) HiddenFn(value func(ctx *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (ir *TimeResolvable[T, Val]) Visible(con ...bool) *TimeResolvable[T, Val] {
	if len(con) > 0 {
		tools.SetFieldValue(&ir.HiddenBool, !con[0])
		return ir
	}
	tools.SetFieldValue(&ir.HiddenBool, false)
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *TimeResolvable[T, Val]) VisibleFn(value func(ctx *ctxForm.Field[T]) bool) *TimeResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, func(ctx *ctxForm.Field[T]) bool {
		return !value(ctx)
	})
	return ir
}

func (r *TimeResolvable[T, Val]) RequiredWith(fields ...string) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
	return r
}

// TODO - update with typing conversions!
func (ir *TimeResolvable[T, Val]) In(allowed ...string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// MinLength validates that the field value is at least the given length.
func (ir *TimeResolvable[T, Val]) MinLength(length int) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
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

// MaxLength validates that the field value does not exceed the given length.
func (ir *TimeResolvable[T, Val]) MaxLength(length int) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLength(length))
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
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (r *TimeResolvable[T, Val]) RequiredIf(field string, equals []string) *TimeResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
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

func (ir *TimeResolvable[T, Val]) Same(other string) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

// ExactLength validates that the field value is exactly the given length.
func (ir *TimeResolvable[T, Val]) ExactLength(length int) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// LengthBetween validates that the field value length is between min and max (inclusive).
func (ir *TimeResolvable[T, Val]) LengthBetween(min, max int) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

func (ir *TimeResolvable[T, Val]) NoImplicitRules() *TimeResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

func (ir *TimeResolvable[T, Val]) DateAfter(min time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfter(min))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateAfterOrEqual(min time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterOrEqual(min))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateBefore(max time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBefore(max))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateBeforeOrEqual(max time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeOrEqual(max))
	return ir
}

func (ir *TimeResolvable[T, Val]) DateEquals(exact time.Time) *TimeResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeEquals(exact))
	return ir
}

// END GENERATED METHODS
