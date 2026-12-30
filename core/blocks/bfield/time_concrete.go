package bfield

import (
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/blocks/bfield/constants"
	"github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type ITimeBlock interface {
	IFieldBlock
	GetMode() config.FlatpickrMode
	GetCustomConfig() map[string]any
	GetPrefixIcon() *icon.Icon
	GetPostfixIcon() *icon.Icon
	BlockComponent(block ITimeBlock) templ.Component
}

type TimeBlock struct {
	ModeConst          config.FlatpickrMode
	CustomConfigMap    map[string]any
	DisplayFormatStr   string
	PrefixIconObj      *icon.Icon
	PostfixIconObj     *icon.Icon
	Time24HrBool       bool
	HasSecondsBool     bool
	WeekNumbersBool    bool
	HasTimeBool        bool
	DefaultHourInt     uint
	DefaultMinuteInt   uint
	AllowInputBool     bool
	MaxDateT           *time.Time
	MinDateT           *time.Time
	WhitelistDatesT    []time.Time
	HideCalendarBool   bool
	NativeMobileBool   bool
	HourIncrementInt   uint
	MinuteIncrementInt uint
	LocationPtr        *time.Location
	// AppLocationPtr is the app's location (config TimeZone), for a block
	// whose LocationPtr is nil. Its resolver sets it.
	AppLocationPtr *time.Location
}

func NewTimeBlock() *TimeBlock {
	return &TimeBlock{
		ModeConst:       constants.TimeMode,
		CustomConfigMap: make(map[string]any),
		PrefixIconObj:   constants.TimePrefixIcon,
	}
}

func (dtb *TimeBlock) GetMode() config.FlatpickrMode {
	return dtb.ModeConst
}

// pickerDay is the day the picker shows for a bound or an allowed date. A
// date and time is an instant, so its day is the one it falls on in the
// field's location, where the server compares it; a date without a time is
// the date it is written with.
func (dtb *TimeBlock) pickerDay(t time.Time) string {
	if dtb.HasTimeBool && !dtb.HideCalendarBool {
		t = t.In(dtb.location())
	}
	return t.Format("2006-01-02")
}

// pickerBound is a MinDate or MaxDate bound as the picker takes it. A date
// and time is an instant, so the picker gets its wall clock in the field's
// location, in the picker's format, rounded inward to the minute (the second
// when the picker shows seconds): the picker then offers no time on the
// bound's day that the server refuses. A time without a date is the clock it
// is written with, rounded the same way. Other bounds are a day (pickerDay).
func (dtb *TimeBlock) pickerBound(t time.Time, min bool) string {
	if !dtb.HasTimeBool && !dtb.HideCalendarBool {
		return dtb.pickerDay(t)
	}
	step, layout := time.Minute, "15:04"
	if dtb.HasSecondsBool {
		step, layout = time.Second, "15:04:05"
	}
	if dtb.HideCalendarBool {
		t = time.Date(0, time.January, 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
	} else {
		t, layout = t.In(dtb.location()), "2006-01-02 "+layout
	}
	if rounded := t.Truncate(step); min && !rounded.Equal(t) {
		t = rounded.Add(step)
	} else {
		t = rounded
	}
	return t.Format(layout)
}

// location is the field's location, or the app's when the field has none (a
// table filter never sets one).
func (dtb *TimeBlock) location() *time.Location {
	if dtb.LocationPtr != nil {
		return dtb.LocationPtr
	}
	if dtb.AppLocationPtr != nil {
		return dtb.AppLocationPtr
	}
	return time.Local
}

func (dtb *TimeBlock) GetCustomConfig() map[string]any {
	configMap := make(map[string]any, len(dtb.CustomConfigMap)+8)

	switch dtb.ModeConst {
	case config.ModeMultiple:
		configMap["mode"] = "multiple"
	case config.ModeRange:
		configMap["mode"] = "range"
	case config.ModeSingle:
		fallthrough
	default:
		configMap["mode"] = "single"
	}

	// Hiding the calendar makes this a time-only picker even when the caller
	// did not also opt into the date-and-time mode.
	hasTime := dtb.HasTimeBool || dtb.HideCalendarBool
	if hasTime {
		configMap["enableTime"] = true
		if dtb.Time24HrBool {
			configMap["time_24hr"] = true
		}
		if dtb.HasSecondsBool {
			configMap["enableSeconds"] = true
		}
	}

	minBound, maxBound := "minDate", "maxDate"
	if dtb.HideCalendarBool {
		minBound, maxBound = "minTime", "maxTime"
	}
	if dtb.MaxDateT != nil {
		configMap[maxBound] = dtb.pickerBound(*dtb.MaxDateT, false)
	}
	if dtb.MinDateT != nil {
		configMap[minBound] = dtb.pickerBound(*dtb.MinDateT, true)
	}
	if len(dtb.WhitelistDatesT) > 0 {
		allowedDates := make([]string, 0, len(dtb.WhitelistDatesT))
		for _, date := range dtb.WhitelistDatesT {
			if date.IsZero() {
				continue
			}
			allowedDates = append(allowedDates, dtb.pickerDay(date))
		}
		if len(allowedDates) > 0 {
			configMap["enable"] = allowedDates
		}
	}
	if dtb.DefaultHourInt != 0 {
		configMap["defaultHour"] = dtb.DefaultHourInt
	}
	if dtb.DefaultMinuteInt != 0 {
		configMap["defaultMinute"] = dtb.DefaultMinuteInt
	}
	if dtb.AllowInputBool {
		configMap["allowInput"] = true
	}
	if dtb.WeekNumbersBool {
		configMap["weekNumbers"] = true
	}

	if dtb.HideCalendarBool {
		configMap["noCalendar"] = true
	}
	if !dtb.NativeMobileBool {
		configMap["disableMobile"] = true
	}
	if dtb.HourIncrementInt != 0 {
		configMap["hourIncrement"] = dtb.HourIncrementInt
	}
	if dtb.MinuteIncrementInt != 0 {
		configMap["minuteIncrement"] = dtb.MinuteIncrementInt
	}

	// Raw Flatpickr options extend the typed configuration. Explicit builder
	// methods below still win over a conflicting raw option.
	for key, value := range dtb.CustomConfigMap {
		configMap[key] = value
	}
	if !dtb.NativeMobileBool {
		configMap["disableMobile"] = true
	} else {
		delete(configMap, "disableMobile")
	}

	// Final override if user specified their own display format
	if dtb.DisplayFormatStr != "" {
		configMap["dateFormat"] = dtb.DisplayFormatStr
	} else if _, own := dtb.CustomConfigMap["dateFormat"]; hasTime && !own {
		dtb.setTimeFormat(configMap)
	}

	return configMap
}

// setTimeFormat sets what the box of a picker with a time shows: the time as
// the picker's own clock has it, with AM or PM unless that is a 24-hour one,
// which the raw options can choose too. A table filter and a broadcast send
// the box's text, and theirs keeps the 24-hour clock: valueFormat, an option
// of Iridium's date picker rather than flatpickr's.
func (dtb *TimeBlock) setTimeFormat(configMap map[string]any) {
	shown, sent := "h:i K", "H:i"
	if dtb.HasSecondsBool {
		shown, sent = "h:i:S K", "H:i:S"
	}
	if !dtb.HideCalendarBool {
		shown, sent = "Y-m-d "+shown, "Y-m-d "+sent
	}
	if configMap["time_24hr"] == true {
		configMap["dateFormat"] = sent
		return
	}
	configMap["dateFormat"] = shown
	configMap["valueFormat"] = sent
}

// ShowsAMPM reports whether the box shows its time with AM and PM although a
// table filter sends it as 14:30 (see setTimeFormat).
func (dtb *TimeBlock) ShowsAMPM() bool {
	_, differs := dtb.GetCustomConfig()["valueFormat"]
	return differs
}

func (dtb *TimeBlock) GetPrefixIcon() *icon.Icon {
	return dtb.PrefixIconObj
}

func (dtb *TimeBlock) GetPostfixIcon() *icon.Icon {
	return dtb.PostfixIconObj
}

func (dtb *TimeBlock) BlockComponent(block ITimeBlock) templ.Component {
	return registry.MustResolveTypedView(viewname.TimePickerBlock, block)
}
