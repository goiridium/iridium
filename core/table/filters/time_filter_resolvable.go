package filters

import (
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	config2 "github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/table/filters/config"
	"github.com/goiridium/iridium/core/tools"
)

// TimeFilterResolvable is the resolvable form of a date/time filter. The
// field-level properties are resolvable; the picker's structural config
// (mode, increments, icons, ...) is static and applied at Resolve.
type TimeFilterResolvable[T core.Model] struct {
	*UniversalFilterResolvable[T]
	*FilterFieldResolvable
	*bfield.TimeBlock
	// The callbacks of MinDateFn, MaxDateFn and WhitelistDatesFn, when set.
	minDate        tools.Resolvable[*ctxdriver.Column, *time.Time]
	maxDate        tools.Resolvable[*ctxdriver.Column, *time.Time]
	whitelistDates tools.Resolvable[*ctxdriver.Column, []time.Time]
}

func NewTime[T core.Model](name string) *TimeFilterResolvable[T] {
	return &TimeFilterResolvable[T]{
		UniversalFilterResolvable: NewUniversalFilterResolvable[T](name),
		FilterFieldResolvable:     NewFilterFieldResolvable(name),
		TimeBlock:                 bfield.NewTimeBlock(),
	}
}

// ---- picker-specific setters (static config) ----

func (dtf *TimeFilterResolvable[T]) Single() *TimeFilterResolvable[T] {
	dtf.ModeConst = config2.ModeSingle
	return dtf
}
func (dtf *TimeFilterResolvable[T]) Multiple() *TimeFilterResolvable[T] {
	dtf.ModeConst = config2.ModeMultiple
	return dtf
}
func (dtf *TimeFilterResolvable[T]) Range() *TimeFilterResolvable[T] {
	dtf.ModeConst = config2.ModeRange
	return dtf
}
func (dtf *TimeFilterResolvable[T]) Mode(mode config2.FlatpickrMode) *TimeFilterResolvable[T] {
	dtf.ModeConst = mode
	return dtf
}
func (dtf *TimeFilterResolvable[T]) CustomConfig(cfg map[string]any) *TimeFilterResolvable[T] {
	dtf.CustomConfigMap = cfg
	return dtf
}

// DisplayFormat sets the text the box shows, as a time field's does. A filter sends that text to its query;
// without a format of its own it sends 2026-06-15 14:30, on a 24-hour clock whatever the box shows.
func (dtf *TimeFilterResolvable[T]) DisplayFormat(format string) *TimeFilterResolvable[T] {
	dtf.DisplayFormatStr = format
	return dtf
}

// Time24Hr gives the picker a 24-hour clock, and shows its time as 14:30 in the box instead of 2:30 PM.
func (dtf *TimeFilterResolvable[T]) Time24Hr(on ...bool) *TimeFilterResolvable[T] {
	dtf.Time24HrBool = len(on) == 0 || on[0]
	return dtf
}
func (dtf *TimeFilterResolvable[T]) HideCalendar(on ...bool) *TimeFilterResolvable[T] {
	dtf.HideCalendarBool = len(on) == 0 || on[0]
	return dtf
}
func (dtf *TimeFilterResolvable[T]) NativeMobile(on ...bool) *TimeFilterResolvable[T] {
	dtf.NativeMobileBool = len(on) == 0 || on[0]
	return dtf
}
func (dtf *TimeFilterResolvable[T]) HourIncrement(increment uint) *TimeFilterResolvable[T] {
	dtf.HourIncrementInt = increment
	return dtf
}
func (dtf *TimeFilterResolvable[T]) MinuteIncrement(increment uint) *TimeFilterResolvable[T] {
	dtf.MinuteIncrementInt = increment
	return dtf
}
func (dtf *TimeFilterResolvable[T]) ShowSeconds(on ...bool) *TimeFilterResolvable[T] {
	dtf.HasSecondsBool = len(on) == 0 || on[0]
	return dtf
}
func (dtf *TimeFilterResolvable[T]) WeekNumbers(on ...bool) *TimeFilterResolvable[T] {
	dtf.WeekNumbersBool = len(on) == 0 || on[0]
	return dtf
}
func (dtf *TimeFilterResolvable[T]) ShowTime(on ...bool) *TimeFilterResolvable[T] {
	dtf.HasTimeBool = len(on) == 0 || on[0]
	return dtf
}
func (dtf *TimeFilterResolvable[T]) DefaultHour(hour uint) *TimeFilterResolvable[T] {
	dtf.DefaultHourInt = hour
	return dtf
}
func (dtf *TimeFilterResolvable[T]) DefaultMinute(minute uint) *TimeFilterResolvable[T] {
	dtf.DefaultMinuteInt = minute
	return dtf
}

// AllowInput lets the user type into the box, as the filter displays its dates. Text that isn't one of them stays in
// the box, with a message that says what is wrong, and the table goes on with the dates it was given last.
func (dtf *TimeFilterResolvable[T]) AllowInput(on ...bool) *TimeFilterResolvable[T] {
	dtf.AllowInputBool = len(on) == 0 || on[0]
	return dtf
}
func (dtf *TimeFilterResolvable[T]) MaxDate(date time.Time) *TimeFilterResolvable[T] {
	dtf.MaxDateT = &date
	dtf.maxDate = tools.Resolvable[*ctxdriver.Column, *time.Time]{}
	return dtf
}

// MaxDateFn resolves the latest selectable date for each request, such as
// today. A nil result leaves the picker unbounded.
func (dtf *TimeFilterResolvable[T]) MaxDateFn(fn func(ctx *ctxdriver.Column) (*time.Time, error)) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&dtf.maxDate, fn)
	return dtf
}

func (dtf *TimeFilterResolvable[T]) MinDate(date time.Time) *TimeFilterResolvable[T] {
	dtf.MinDateT = &date
	dtf.minDate = tools.Resolvable[*ctxdriver.Column, *time.Time]{}
	return dtf
}

// MinDateFn resolves the earliest selectable date for each request. A nil
// result leaves the picker unbounded.
func (dtf *TimeFilterResolvable[T]) MinDateFn(fn func(ctx *ctxdriver.Column) (*time.Time, error)) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&dtf.minDate, fn)
	return dtf
}

func (dtf *TimeFilterResolvable[T]) WhitelistDates(dates ...time.Time) *TimeFilterResolvable[T] {
	dtf.WhitelistDatesT = dates
	dtf.whitelistDates = tools.Resolvable[*ctxdriver.Column, []time.Time]{}
	return dtf
}

// WhitelistDatesFn resolves the only selectable dates for each request, such
// as the days that have data. An empty result allows every date.
func (dtf *TimeFilterResolvable[T]) WhitelistDatesFn(fn func(ctx *ctxdriver.Column) ([]time.Time, error)) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&dtf.whitelistDates, fn)
	return dtf
}
func (dtf *TimeFilterResolvable[T]) PrefixIcon(ic *icon.Icon) *TimeFilterResolvable[T] {
	dtf.PrefixIconObj = ic
	return dtf
}
func (dtf *TimeFilterResolvable[T]) PostfixIcon(ic *icon.Icon) *TimeFilterResolvable[T] {
	dtf.PostfixIconObj = ic
	return dtf
}

// Resolve assembles the concrete time filter for this request.
func (dtf *TimeFilterResolvable[T]) Resolve(ctx *ctxdriver.Column) ITableFilter[T] {
	concrete := NewTimeFilterConcrete[T](dtf.GetKey())
	concrete.UniversalFilter = dtf.UniversalFilterResolvable.Resolve()
	concrete.FilterField = dtf.FilterFieldResolvable.Resolve(ctx)
	// The request's settings (the app's location, per-request bounds) go on
	// a copy: the static block is shared.
	block := *dtf.TimeBlock
	block.AppLocationPtr = ctxbase.ConfigFor(ctx).GetLocation()
	concrete.TimeBlock = &block
	if dtf.minDate.IsSet() {
		block.MinDateT = dtf.minDate.Get(ctx)
	}
	if dtf.maxDate.IsSet() {
		block.MaxDateT = dtf.maxDate.Get(ctx)
	}
	if dtf.whitelistDates.IsSet() {
		block.WhitelistDatesT = dtf.whitelistDates.Get(ctx)
	}
	// The picker shows the table's current value: the default on a first load,
	// or a date carried in a shared link.
	if ctx != nil {
		if values, ok := ctx.TableRequest.FilterValues(dtf.GetKey()); ok {
			concrete.FilterField.ValueArr = pickerValues(values, concrete.ModeConst == config2.ModeRange)
		}
	}
	return concrete
}

// pickerValues drops empty values and gives a range its two dates (see
// driver.Filter.Range).
func pickerValues(values []string, isRange bool) []string {
	if isRange {
		if from, to, ok := (driver.Filter{Values: values}).Range(); ok {
			return []string{from, to}
		}
		return nil
	}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// Label sets the filter's label. Without one, the label is the filter's name
// in words: "Published at" for PublishedAt.
func (swc *TimeFilterResolvable[T]) Label(label string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.LabelStr, label)
	return swc
}

// LabelFn is a callback alias for Label
func (swc *TimeFilterResolvable[T]) LabelFn(fn func(ctx *ctxdriver.Column) (string, error)) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.LabelStr, fn)
	return swc
}

// Inline specifies if the label should be placed inline with the filter component
func (swc *TimeFilterResolvable[T]) Inline(on ...bool) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.InlineBool, len(on) == 0 || on[0])
	return swc
}

// Description specifies the filter component's description (if applicable)
func (swc *TimeFilterResolvable[T]) Description(des string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.DescriptionStr, des)
	return swc
}

// DescriptionFn is a callback alias for Description
func (swc *TimeFilterResolvable[T]) DescriptionFn(fn func(ctx *ctxdriver.Column) (string, error)) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.DescriptionStr, fn)
	return swc
}

// Tooltip specifies the tooltip of the filter component
func (swc *TimeFilterResolvable[T]) Tooltip(tip string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.TooltipStr, tip)
	return swc
}

// TooltipFn is a callback alias for Tooltip
func (swc *TimeFilterResolvable[T]) TooltipFn(fn func(ctx *ctxdriver.Column) (string, error)) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.TooltipStr, fn)
	return swc
}

// Disabled shows the filter but keeps the user from changing it. The table
// ignores any value a request gives a disabled filter and applies its default
// (or no value), so a disabled filter can keep a user to one scope.
func (swc *TimeFilterResolvable[T]) Disabled(on ...bool) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.DisabledBool, len(on) == 0 || on[0])
	return swc
}

// DisabledFn is a callback alias for Disabled
func (swc *TimeFilterResolvable[T]) DisabledFn(fn func(ctx *ctxdriver.Column) (bool, error)) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.DisabledBool, fn)
	return swc
}

// Hidden hides the filter's control for this request. A hidden filter still
// takes the value a request gives it (a field's Broadcast, a link into the
// table), so it is not access control: scope the rows in the driver
// (DriverFn, WithGlobalQuery), or lock the filter with Disabled or DisabledFn.
func (swc *TimeFilterResolvable[T]) Hidden(on ...bool) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.HiddenBool, len(on) == 0 || on[0])
	return swc
}

// HiddenFn is a callback alias for Hidden
func (swc *TimeFilterResolvable[T]) HiddenFn(fn func(ctx *ctxdriver.Column) (bool, error)) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.HiddenBool, fn)
	return swc
}

// Attributes allows you to supply custom HTML attributes to this filter. A
// class joins the filter element's own classes.
func (swc *TimeFilterResolvable[T]) Attributes(attrs templ.Attributes) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.AttributesMap, map[string]any(attrs))
	return swc
}

// DefaultValue specifies the default value for this filter element
func (swc *TimeFilterResolvable[T]) DefaultValue(value string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, []string{value})
	return swc
}

// DefaultValueFn is a callback alias for DefaultValue, resolved for each request
func (swc *TimeFilterResolvable[T]) DefaultValueFn(fn func(ctx *ctxdriver.Column) (string, error)) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, tools.MapFn(fn, func(value string) []string { return []string{value} }))
	return swc
}

// DefaultValueArr specifies the default values for this filter element
func (swc *TimeFilterResolvable[T]) DefaultValueArr(value []string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, value)
	return swc
}

// DefaultValueArrFn is a callback alias for DefaultValueArr, resolved for each request
func (swc *TimeFilterResolvable[T]) DefaultValueArrFn(fn func(ctx *ctxdriver.Column) ([]string, error)) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, fn)
	return swc
}

// HideFromActiveFilters keeps this filter out of the active-filters bar and Clear All.
func (swc *TimeFilterResolvable[T]) HideFromActiveFilters(on ...bool) *TimeFilterResolvable[T] {
	swc.HideFromActiveFiltersBool = len(on) == 0 || on[0]
	return swc
}

// Pinned places this filter to the right of the filter modal inline with your search bar.
func (swc *TimeFilterResolvable[T]) Pinned(on ...bool) *TimeFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.Pinned)
		return swc
	}
	swc.PositionSet.Add(config.Pinned)
	return swc
}

// AboveTable places this filter above the table.
func (swc *TimeFilterResolvable[T]) AboveTable(on ...bool) *TimeFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.AboveTable)
		return swc
	}
	swc.PositionSet.Add(config.AboveTable)
	return swc
}

// InFilterModal places this filter in the filter modal.
func (swc *TimeFilterResolvable[T]) InFilterModal(on ...bool) *TimeFilterResolvable[T] {
	if len(on) > 0 && !on[0] {
		swc.PositionSet.Delete(config.Modal)
		return swc
	}
	swc.PositionSet.Add(config.Modal)
	return swc
}

// END GENERATED METHODS
