package bfield

import (
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/bfield/constants"
	"github.com/iridiumgo/iridium/core/field/components/config"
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

func (dtb *TimeBlock) GetCustomConfig() map[string]any {
	if dtb.CustomConfigMap != nil && len(dtb.CustomConfigMap) > 0 {
		configMap := make(map[string]any, len(dtb.CustomConfigMap)+1)
		for key, value := range dtb.CustomConfigMap {
			configMap[key] = value
		}
		if !dtb.NativeMobileBool {
			configMap["disableMobile"] = true
		} else {
			delete(configMap, "disableMobile")
		}
		if dtb.DisplayFormatStr != "" {
			configMap["dateFormat"] = dtb.DisplayFormatStr
		}
		return configMap
	}
	configMap := make(map[string]any)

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
	if dtb.HasTimeBool || dtb.HideCalendarBool {
		configMap["enableTime"] = true
		if dtb.Time24HrBool {
			configMap["time_24hr"] = true
		}

		if dtb.HideCalendarBool {
			if dtb.HasSecondsBool {
				configMap["enableSeconds"] = true
				configMap["dateFormat"] = "H:i:S"
			} else {
				configMap["dateFormat"] = "H:i"
			}
		} else {
			if dtb.HasSecondsBool {
				configMap["enableSeconds"] = true
				configMap["dateFormat"] = "Y-m-d H:i:S"
			} else {
				configMap["dateFormat"] = "Y-m-d H:i"
			}
		}
	}

	if dtb.MaxDateT != nil {
		configMap["maxDate"] = dtb.MaxDateT.Format("2006-01-02")
	}
	if dtb.MinDateT != nil {
		configMap["minDate"] = dtb.MinDateT.Format("2006-01-02")
	}
	if len(dtb.WhitelistDatesT) > 0 {
		allowedDates := make([]string, 0, len(dtb.WhitelistDatesT))
		for _, date := range dtb.WhitelistDatesT {
			if date.IsZero() {
				continue
			}
			allowedDates = append(allowedDates, date.Format("2006-01-02"))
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

	// Final override if user specified their own display format
	if dtb.DisplayFormatStr != "" {
		configMap["dateFormat"] = dtb.DisplayFormatStr
	}

	return configMap
}

func (dtb *TimeBlock) GetPrefixIcon() *icon.Icon {
	return dtb.PrefixIconObj
}

func (dtb *TimeBlock) GetPostfixIcon() *icon.Icon {
	return dtb.PostfixIconObj
}

func (dtb *TimeBlock) BlockComponent(block ITimeBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.TimePickerBlock, block)
}
