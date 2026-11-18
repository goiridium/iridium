package bfield

import (
	"time"

	"github.com/goiridium/iridium/core/blocks/bfield/constants"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/tools"
	"github.com/iridiumgo/iridium-icons/icon"
)

type TimeBlockResolvable[Ctx ctxBase.CustomContext] struct {
	ModeConst          tools.Resolvable[Ctx, config.FlatpickrMode]
	CustomConfigMap    tools.Resolvable[Ctx, map[string]any]
	PrefixIconObj      tools.Resolvable[Ctx, *icon.Icon]
	PostfixIconObj     tools.Resolvable[Ctx, *icon.Icon]
	DisplayFormatStr   tools.Resolvable[Ctx, string]
	Time24HrBool       tools.Resolvable[Ctx, bool]
	HasSecondsBool     tools.Resolvable[Ctx, bool]
	WeekNumbersBool    tools.Resolvable[Ctx, bool]
	HasTimeBool        tools.Resolvable[Ctx, bool]
	DefaultHourInt     tools.Resolvable[Ctx, uint]
	DefaultMinuteInt   tools.Resolvable[Ctx, uint]
	AllowInputBool     tools.Resolvable[Ctx, bool]
	HideCalendarBool   tools.Resolvable[Ctx, bool]
	MaxDateT           tools.Resolvable[Ctx, *time.Time]
	MinDateT           tools.Resolvable[Ctx, *time.Time]
	WhitelistDatesT    tools.Resolvable[Ctx, []time.Time]
	NativeMobileBool   tools.Resolvable[Ctx, bool]
	HourIncrementInt   tools.Resolvable[Ctx, uint]
	MinuteIncrementInt tools.Resolvable[Ctx, uint]
	LocationPtr        tools.Resolvable[Ctx, *time.Location]
	SetMode            bool
}

func NewTimeBlockResolvable[Ctx ctxBase.CustomContext]() *TimeBlockResolvable[Ctx] {
	return &TimeBlockResolvable[Ctx]{
		ModeConst:       tools.Resolvable[Ctx, config.FlatpickrMode]{IsStatic: true, StaticValue: constants.TimeMode},
		CustomConfigMap: tools.Resolvable[Ctx, map[string]any]{IsStatic: true, StaticValue: make(map[string]any)},
		PrefixIconObj:   tools.Resolvable[Ctx, *icon.Icon]{IsStatic: true, StaticValue: constants.TimePrefixIcon},
	}
}

func (i *TimeBlockResolvable[Ctx]) Clone() *TimeBlockResolvable[Ctx] {
	return &TimeBlockResolvable[Ctx]{
		ModeConst:          i.ModeConst,
		CustomConfigMap:    i.CustomConfigMap,
		PrefixIconObj:      i.PrefixIconObj,
		PostfixIconObj:     i.PostfixIconObj,
		DisplayFormatStr:   i.DisplayFormatStr,
		Time24HrBool:       i.Time24HrBool,
		HasSecondsBool:     i.HasSecondsBool,
		WeekNumbersBool:    i.WeekNumbersBool,
		HasTimeBool:        i.HasTimeBool,
		DefaultHourInt:     i.DefaultHourInt,
		DefaultMinuteInt:   i.DefaultMinuteInt,
		AllowInputBool:     i.AllowInputBool,
		MaxDateT:           i.MaxDateT,
		MinDateT:           i.MinDateT,
		WhitelistDatesT:    i.WhitelistDatesT,
		HourIncrementInt:   i.HourIncrementInt,
		MinuteIncrementInt: i.MinuteIncrementInt,
		LocationPtr:        i.LocationPtr,
		NativeMobileBool:   i.NativeMobileBool,
		HideCalendarBool:   i.HideCalendarBool,
		SetMode:            i.SetMode,
	}
}
