package components

import (
	"fmt"
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	appconfig "github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/rules"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type TimeConcrete struct {
	*field.BaseFormFieldConcrete
	*bfield.TimeBlock
}

func (i *TimeConcrete) GetName() string {
	return i.DataPathStr
}

func NewTimeConcrete(name string) *TimeConcrete {
	return &TimeConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		TimeBlock:             bfield.NewTimeBlock(),
	}
}

// Timezone configures this field with an IANA timezone name. Invalid names are
// developer configuration errors and fail immediately.
func (i *TimeConcrete) Timezone(name string) *TimeConcrete {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("invalid timezone %q: %v", name, err))
	}
	return i.Location(location)
}

// Location configures this field with any time.Location, including locations
// created with time.FixedZone.
func (i *TimeConcrete) Location(location *time.Location) *TimeConcrete {
	if location == nil {
		panic("time field location cannot be nil")
	}
	i.LocationPtr = location
	return i
}

// Single sets the picker to single date selection. This is the default mode.
func (i *TimeConcrete) Single() *TimeConcrete {
	i.ModeConst = config.ModeSingle
	return i
}

// Multiple sets the picker to multiple date selection.
func (i *TimeConcrete) Multiple() *TimeConcrete {
	i.ModeConst = config.ModeMultiple
	return i
}

// Range sets the picker to a date range selection.
func (i *TimeConcrete) Range() *TimeConcrete {
	i.ModeConst = config.ModeRange
	return i
}

// CustomConfig passes a raw flatpickr configuration map to the picker.
func (i *TimeConcrete) CustomConfig(config map[string]any) *TimeConcrete {
	i.CustomConfigMap = config
	return i
}

// DisplayFormat overrides the picker's display date format.
func (i *TimeConcrete) DisplayFormat(format string) *TimeConcrete {
	i.DisplayFormatStr = format
	return i
}

// Time24Hr forces the picker to use 24 hour time.
func (i *TimeConcrete) Time24Hr() *TimeConcrete {
	i.Time24HrBool = true
	return i
}

// HideCalendar hides the calendar, leaving only the time input.
func (i *TimeConcrete) HideCalendar() *TimeConcrete {
	i.HideCalendarBool = true
	return i
}

// NativeMobile uses the browser's native picker on mobile instead of flatpickr.
func (i *TimeConcrete) NativeMobile() *TimeConcrete {
	i.NativeMobileBool = true
	return i
}

// HourIncrement sets the step for the hour selector.
func (i *TimeConcrete) HourIncrement(increment uint) *TimeConcrete {
	i.HourIncrementInt = increment
	return i
}

// MinuteIncrement sets the step for the minute selector.
func (i *TimeConcrete) MinuteIncrement(increment uint) *TimeConcrete {
	i.MinuteIncrementInt = increment
	return i
}

// ShowSeconds includes seconds in the time selection.
func (i *TimeConcrete) ShowSeconds() *TimeConcrete {
	i.HasSecondsBool = true
	return i
}

// WeekNumbers shows week numbers in the calendar.
func (i *TimeConcrete) WeekNumbers() *TimeConcrete {
	i.WeekNumbersBool = true
	return i
}

// ShowTime includes a time picker alongside the calendar.
func (i *TimeConcrete) ShowTime() *TimeConcrete {
	i.HasTimeBool = true
	return i
}

// DefaultHour sets the initially selected hour.
func (i *TimeConcrete) DefaultHour(hour uint) *TimeConcrete {
	i.DefaultHourInt = hour
	return i
}

// DefaultMinute sets the initially selected minute.
func (i *TimeConcrete) DefaultMinute(minute uint) *TimeConcrete {
	i.DefaultMinuteInt = minute
	return i
}

// AllowInput allows users to type dates directly into the picker input.
func (i *TimeConcrete) AllowInput() *TimeConcrete {
	i.AllowInputBool = true
	return i
}

// MaxDate sets the latest selectable date.
func (i *TimeConcrete) MaxDate(date time.Time) *TimeConcrete {
	i.MaxDateT = &date
	return i
}

// MinDate sets the earliest selectable date.
func (i *TimeConcrete) MinDate(date time.Time) *TimeConcrete {
	i.MinDateT = &date
	return i
}

// WhitelistDates restricts selectable dates to the given set.
func (i *TimeConcrete) WhitelistDates(dates ...time.Time) *TimeConcrete {
	i.WhitelistDatesT = dates
	return i
}

// PrefixIcon sets an icon to render before the picker input.
func (i *TimeConcrete) PrefixIcon(icon *icon.Icon) *TimeConcrete {
	i.PrefixIconObj = icon
	return i
}

// PostfixIcon sets an icon to render after the picker input.
func (i *TimeConcrete) PostfixIcon(icon *icon.Icon) *TimeConcrete {
	i.PostfixIconObj = icon
	return i
}

func (i *TimeConcrete) GenerateImplicitRules() []rules.IRule {
	if i.ImplicitRulesBool == false {
		return []rules.IRule{}
	}

	outRules := i.BaseFormFieldConcrete.GenerateImplicitRules()

	outRules = append(outRules, rules.DateTime())

	switch i.ModeConst {
	case config.ModeSingle:
		outRules = append(outRules, rules.Single())

	case config.ModeMultiple:

	case config.ModeRange:
	}

	maxDate, minDate := i.MaxDateT, i.MinDateT
	if i.HideCalendarBool {
		// A time-only value is a clock on 0000-01-01 in the field's location:
		// compare the bounds' clocks, whatever date they were written with.
		location := i.LocationPtr
		if location == nil {
			location = appconfig.Config.GetLocation()
		}
		maxDate, minDate = clockBound(maxDate, location), clockBound(minDate, location)
	} else if !i.HasTimeBool {
		// A date-only value is a calendar date: compare the bounds' dates.
		maxDate, minDate = dateBound(maxDate), dateBound(minDate)
	}
	if maxDate != nil {
		outRules = append(outRules, rules.TimeBeforeOrEqual(*maxDate))
	}
	if minDate != nil {
		outRules = append(outRules, rules.TimeAfterOrEqual(*minDate))
	}
	if len(i.WhitelistDatesT) > 0 {
		outRules = append(outRules, rules.TimeInDates(i.WhitelistDatesT))
	}
	if i.HourIncrementInt != 0 {
		outRules = append(outRules, rules.HourIncrement(i.HourIncrementInt))
	}
	if i.MinuteIncrementInt != 0 {
		outRules = append(outRules, rules.MinuteIncrement(i.MinuteIncrementInt))
	}

	return outRules
}

func (cr *TimeConcrete) Component() templ.Component {
	if cr.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.FormTimePicker, cr)
}

// clockBound is a time-only field's bound: its wall clock on 0000-01-01 in
// location, as the field's values are.
func clockBound(bound *time.Time, location *time.Location) *time.Time {
	if bound == nil {
		return nil
	}
	clock := timeOnlyClock(*bound, location)
	return &clock
}

// dateBound is a date-only field's bound: the date it is written with, at
// midnight UTC, as the field's values are.
func dateBound(bound *time.Time) *time.Time {
	if bound == nil {
		return nil
	}
	date := calendarDate(*bound)
	return &date
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Label allows you to set a custom label for your field.
func (c *TimeConcrete) Label(label string) *TimeConcrete {
	c.LabelStr = label
	return c
}

// Tooltip is a method to set the tooltip for a particular field
func (c *TimeConcrete) Tooltip(tip string) *TimeConcrete {
	c.TooltipStr = tip
	return c
}

// Description is a method to set the description for a particular field
func (c *TimeConcrete) Description(description string) *TimeConcrete {
	c.DescriptionStr = description
	return c
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label.
func (c *TimeConcrete) Required() *TimeConcrete {
	c.RequiredBool = true
	return c
}

// HideRequired hides the required indicator without changing validation.
func (c *TimeConcrete) HideRequired() *TimeConcrete {
	c.HideRequiredBool = true
	return c
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (c *TimeConcrete) Disabled() *TimeConcrete {
	c.DisabledBool = true
	return c
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (c *TimeConcrete) ReadOnly() *TimeConcrete {
	c.ReadOnlyBool = true
	return c
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model.
func (c *TimeConcrete) Dehydrated() *TimeConcrete {
	c.DehydratedBool = true
	return c
}

// DefaultValue allows you to set a default value for your field.
func (c *TimeConcrete) DefaultValue(value string) *TimeConcrete {
	c.DefaultValueArr = []string{value}
	return c
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (c *TimeConcrete) Live() *TimeConcrete {
	c.LiveBool = true
	return c
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (c *TimeConcrete) DebounceMs(debounce uint) *TimeConcrete {
	c.DebounceMsInt = debounce
	return c
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (c *TimeConcrete) ColumnSpan(spans any) *TimeConcrete {
	c.BaseFieldConcrete.ColumnSpan(spans)
	return c
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (c *TimeConcrete) ColumnSpanFixed(spans int) *TimeConcrete {
	c.ColumnSpanMap = map[string]int{"xs": spans}
	return c
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (c *TimeConcrete) ColumnSpanFull() *TimeConcrete {
	c.ColumnSpanMap = map[string]int{}
	return c
}

// Attributes allows you to provide custom attributes applied inline to your field's element.
func (c *TimeConcrete) Attributes(attributes templ.Attributes) *TimeConcrete {
	c.AttributesMap = attributes
	return c
}

// Inline will make your label sit inline with the field input instead of above it.
func (c *TimeConcrete) Inline() *TimeConcrete {
	c.InlineBool = true
	return c
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (c *TimeConcrete) Hidden() *TimeConcrete {
	c.HiddenBool = true
	return c
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (c *TimeConcrete) Visible(con ...bool) *TimeConcrete {
	if len(con) > 0 {
		c.HiddenBool = !con[0]
		return c
	}
	c.HiddenBool = false
	return c
}

// NoImplicitRules disables any automatically-applied validation rules for this field.
func (c *TimeConcrete) NoImplicitRules() *TimeConcrete {
	c.ImplicitRulesBool = false
	return c
}

// END GENERATED METHODS
