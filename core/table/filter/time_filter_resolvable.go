package filter

import (
	"strings"
	"time"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	config2 "github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/table/filter/config"
	"github.com/iridiumgo/iridium/core/tools"
)

// TimeFilterResolvable is the resolvable form of a date/time filter. The
// field-level properties are resolvable; the picker's structural config
// (mode, increments, icons, ...) is static and applied at Resolve.
type TimeFilterResolvable[T core.Model] struct {
	*UniversalFilterResolvable[T]
	*FilterFieldResolvable
	*bfield.TimeBlock
	minDateFn        func(ctx *ctxDriver.Column) *time.Time
	maxDateFn        func(ctx *ctxDriver.Column) *time.Time
	whitelistDatesFn func(ctx *ctxDriver.Column) []time.Time
}

func NewTimeFilterResolvable[T core.Model](name string) *TimeFilterResolvable[T] {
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
func (dtf *TimeFilterResolvable[T]) DisplayFormat(format string) *TimeFilterResolvable[T] {
	dtf.DisplayFormatStr = format
	return dtf
}
func (dtf *TimeFilterResolvable[T]) Time24Hr() *TimeFilterResolvable[T] {
	dtf.Time24HrBool = true
	return dtf
}
func (dtf *TimeFilterResolvable[T]) HideCalendar() *TimeFilterResolvable[T] {
	dtf.HideCalendarBool = true
	return dtf
}
func (dtf *TimeFilterResolvable[T]) NativeMobile() *TimeFilterResolvable[T] {
	dtf.NativeMobileBool = true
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
func (dtf *TimeFilterResolvable[T]) ShowSeconds() *TimeFilterResolvable[T] {
	dtf.HasSecondsBool = true
	return dtf
}
func (dtf *TimeFilterResolvable[T]) WeekNumbers() *TimeFilterResolvable[T] {
	dtf.WeekNumbersBool = true
	return dtf
}
func (dtf *TimeFilterResolvable[T]) ShowTime() *TimeFilterResolvable[T] {
	dtf.HasTimeBool = true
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
func (dtf *TimeFilterResolvable[T]) AllowInput() *TimeFilterResolvable[T] {
	dtf.AllowInputBool = true
	return dtf
}
func (dtf *TimeFilterResolvable[T]) MaxDate(date time.Time) *TimeFilterResolvable[T] {
	dtf.MaxDateT = &date
	dtf.maxDateFn = nil
	return dtf
}

// MaxDateFn resolves the latest selectable date for each request, such as
// today. A nil result leaves the picker unbounded.
func (dtf *TimeFilterResolvable[T]) MaxDateFn(fn func(ctx *ctxDriver.Column) *time.Time) *TimeFilterResolvable[T] {
	dtf.maxDateFn = fn
	return dtf
}

func (dtf *TimeFilterResolvable[T]) MinDate(date time.Time) *TimeFilterResolvable[T] {
	dtf.MinDateT = &date
	dtf.minDateFn = nil
	return dtf
}

// MinDateFn resolves the earliest selectable date for each request. A nil
// result leaves the picker unbounded.
func (dtf *TimeFilterResolvable[T]) MinDateFn(fn func(ctx *ctxDriver.Column) *time.Time) *TimeFilterResolvable[T] {
	dtf.minDateFn = fn
	return dtf
}

func (dtf *TimeFilterResolvable[T]) WhitelistDates(dates ...time.Time) *TimeFilterResolvable[T] {
	dtf.WhitelistDatesT = dates
	dtf.whitelistDatesFn = nil
	return dtf
}

// WhitelistDatesFn resolves the only selectable dates for each request, such
// as the days that have data. An empty result allows every date.
func (dtf *TimeFilterResolvable[T]) WhitelistDatesFn(fn func(ctx *ctxDriver.Column) []time.Time) *TimeFilterResolvable[T] {
	dtf.whitelistDatesFn = fn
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
func (dtf *TimeFilterResolvable[T]) Resolve(ctx *ctxDriver.Column) ITableFilter[T] {
	concrete := NewTimeFilterConcrete[T](dtf.GetKey())
	concrete.UniversalFilter = dtf.UniversalFilterResolvable.Resolve()
	concrete.FilterField = dtf.FilterFieldResolvable.Resolve(ctx)
	concrete.TimeBlock = dtf.TimeBlock
	if dtf.minDateFn != nil || dtf.maxDateFn != nil || dtf.whitelistDatesFn != nil {
		// Per-request bounds go on a copy; the static block is shared.
		block := *dtf.TimeBlock
		if dtf.minDateFn != nil {
			block.MinDateT = dtf.minDateFn(ctx)
		}
		if dtf.maxDateFn != nil {
			block.MaxDateT = dtf.maxDateFn(ctx)
		}
		if dtf.whitelistDatesFn != nil {
			block.WhitelistDatesT = dtf.whitelistDatesFn(ctx)
		}
		concrete.TimeBlock = &block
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
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Label specifies the label of the filter element
func (swc *TimeFilterResolvable[T]) Label(label string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.LabelStr, label)
	return swc
}

// LabelFn is a callback alias for Label
func (swc *TimeFilterResolvable[T]) LabelFn(fn func(ctx *ctxDriver.Column) string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.LabelStr, fn)
	return swc
}

// Inline specifies if the label should be placed inline with the filter component
func (swc *TimeFilterResolvable[T]) Inline() *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.InlineBool, true)
	return swc
}

// Description specifies the filter component's description (if applicable)
func (swc *TimeFilterResolvable[T]) Description(des string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.DescriptionStr, des)
	return swc
}

// DescriptionFn is a callback alias for Description
func (swc *TimeFilterResolvable[T]) DescriptionFn(fn func(ctx *ctxDriver.Column) string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.DescriptionStr, fn)
	return swc
}

// Tooltip specifies the tooltip of the filter component
func (swc *TimeFilterResolvable[T]) Tooltip(tip string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.TooltipStr, tip)
	return swc
}

// TooltipFn is a callback alias for Tooltip
func (swc *TimeFilterResolvable[T]) TooltipFn(fn func(ctx *ctxDriver.Column) string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.TooltipStr, fn)
	return swc
}

// Disabled shows the filter but keeps the user from changing it. The table
// ignores any value a request gives a disabled filter and applies its default
// (or no value), so a disabled filter can keep a user to one scope.
func (swc *TimeFilterResolvable[T]) Disabled() *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.DisabledBool, true)
	return swc
}

// DisabledFn is a callback alias for Disabled
func (swc *TimeFilterResolvable[T]) DisabledFn(fn func(ctx *ctxDriver.Column) bool) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.DisabledBool, fn)
	return swc
}

// Hidden hides the filter's control for this request. A hidden filter still
// takes the value a request gives it (a field's Broadcast, a link into the
// table), so it is not access control: scope the rows in the driver
// (DriverFn, WithGlobalQuery), or lock the filter with Disabled or DisabledFn.
func (swc *TimeFilterResolvable[T]) Hidden() *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.HiddenBool, true)
	return swc
}

// HiddenFn is a callback alias for Hidden
func (swc *TimeFilterResolvable[T]) HiddenFn(fn func(ctx *ctxDriver.Column) bool) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.HiddenBool, fn)
	return swc
}

// Attributes allows you to supply custom HTML attributes to this filter. A
// class joins the filter element's own classes.
func (swc *TimeFilterResolvable[T]) Attributes(attrs map[string]any) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.AttributesMap, attrs)
	return swc
}

// DefaultValue specifies the default value for this filter element
func (swc *TimeFilterResolvable[T]) DefaultValue(value string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, []string{value})
	return swc
}

// DefaultValueFn is a callback alias for DefaultValue, resolved for each request
func (swc *TimeFilterResolvable[T]) DefaultValueFn(fn func(ctx *ctxDriver.Column) string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, func(ctx *ctxDriver.Column) []string {
		return []string{fn(ctx)}
	})
	return swc
}

// DefaultValueArr specifies the default values for this filter element
func (swc *TimeFilterResolvable[T]) DefaultValueArr(value []string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, value)
	return swc
}

// DefaultValueArrFn is a callback alias for DefaultValueArr, resolved for each request
func (swc *TimeFilterResolvable[T]) DefaultValueArrFn(fn func(ctx *ctxDriver.Column) []string) *TimeFilterResolvable[T] {
	tools.SetFieldValue(&swc.FilterFieldResolvable.DefaultValueArr, fn)
	return swc
}

// HideFromActiveFilters keeps this filter out of the active-filters bar and Clear All.
func (swc *TimeFilterResolvable[T]) HideFromActiveFilters() *TimeFilterResolvable[T] {
	swc.HideFromActiveFiltersBool = true
	return swc
}

// Pinned places this filter to the right of the filter modal inline with your search bar.
func (swc *TimeFilterResolvable[T]) Pinned() *TimeFilterResolvable[T] {
	swc.PositionSet.Add(config.Pinned)
	return swc
}

// AboveTable places this filter above the table.
func (swc *TimeFilterResolvable[T]) AboveTable() *TimeFilterResolvable[T] {
	swc.PositionSet.Add(config.AboveTable)
	return swc
}

// InFilterModal places this filter in the filter modal.
func (swc *TimeFilterResolvable[T]) InFilterModal() *TimeFilterResolvable[T] {
	swc.PositionSet.Add(config.Modal)
	return swc
}

// END GENERATED METHODS
