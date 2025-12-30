package field

import (
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/view/icon"
	"github.com/iridiumgo/iridium/view/icon/icons"
)

type IDateTimeBlock interface {
	IFieldBlock
	GetMode() config.FlatpickrMode
	GetCustomConfig() map[string]any
	GetPrefixIcon() *icon.Icon
	GetPostfixIcon() *icon.Icon
	BlockComponent(block IDateTimeBlock) templ.Component
}

type DateTimeBlock struct {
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
	HideCalendarBool   bool
	DisableMobileBool  bool
	HourIncrementInt   uint
	MinuteIncrementInt uint
}

func NewDateTimeBlock() *DateTimeBlock {
	return &DateTimeBlock{
		ModeConst:       config.ModeSingle,
		CustomConfigMap: make(map[string]any),
		PrefixIconObj:   icons.Calendar,
	}
}

func (dtb *DateTimeBlock) GetMode() config.FlatpickrMode {
	return dtb.ModeConst
}

func (dtb *DateTimeBlock) GetCustomConfig() map[string]any {
	if dtb.CustomConfigMap != nil && len(dtb.CustomConfigMap) > 0 {
		return dtb.CustomConfigMap
	}
	configMap := make(map[string]interface{})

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

	// Set date format
	if dtb.HasTimeBool {
		configMap["enableTime"] = true
		if dtb.Time24HrBool {
			configMap["time_24hr"] = true
		}

		if dtb.HideCalendarBool {
			if dtb.HasSecondsBool {
				configMap["enableSeconds"] = true
				configMap["dateFormat"] = "H:i:s"
			} else {
				configMap["dateFormat"] = "H:i"
			}
		} else {
			if dtb.HasSecondsBool {
				configMap["enableSeconds"] = true
				configMap["dateFormat"] = "Y-m-d H:i:s"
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
		configMap["showWeekNumbers"] = true
	}

	if dtb.HideCalendarBool {
		configMap["noCalendar"] = true
	}
	if dtb.DisableMobileBool {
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

func (dtb *DateTimeBlock) GetPrefixIcon() *icon.Icon {
	return dtb.PrefixIconObj
}

func (dtb *DateTimeBlock) GetPostfixIcon() *icon.Icon {
	return dtb.PostfixIconObj
}

func (dtb *DateTimeBlock) BlockComponent(block IDateTimeBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.DateTimePickerBlock, block)
}
