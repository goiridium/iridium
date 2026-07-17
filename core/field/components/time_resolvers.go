package components

import (
	"time"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/types"
)

func RegisterDateTime[T core.Model]() {
	reg[T, time.Time]()
}

func reg[T core.Model, val types.StateValue]() {
	registerComponentResolverOnce[*TimeResolvable[T, val]](func() {
		registerTimeResolver[T, val]()
	})
}

func registerTimeResolver[T core.Model, val types.StateValue]() {
	bootstrap.RegisterContextResolver[*TimeResolvable[T, val], *TimeConcrete, *ctxForm.Field[T]](
		resolvers.TimeResolver,
		func(ctx *ctxForm.Field[T], i *TimeResolvable[T, val]) (*TimeConcrete, error) {
			dateTimeConcrete := &TimeConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				TimeBlock: &bfield.TimeBlock{
					ModeConst:          i.ModeConst.Get(ctx),
					CustomConfigMap:    i.CustomConfigMap.Get(ctx),
					DisplayFormatStr:   i.DisplayFormatStr.Get(ctx),
					PrefixIconObj:      i.PrefixIconObj.Get(ctx),
					PostfixIconObj:     i.PostfixIconObj.Get(ctx),
					Time24HrBool:       i.Time24HrBool.Get(ctx),
					HasSecondsBool:     i.HasSecondsBool.Get(ctx),
					WeekNumbersBool:    i.WeekNumbersBool.Get(ctx),
					HasTimeBool:        i.HasTimeBool.Get(ctx),
					DefaultHourInt:     i.DefaultHourInt.Get(ctx),
					DefaultMinuteInt:   i.DefaultMinuteInt.Get(ctx),
					AllowInputBool:     i.AllowInputBool.Get(ctx),
					MaxDateT:           i.MaxDateT.Get(ctx),
					MinDateT:           i.MinDateT.Get(ctx),
					WhitelistDatesT:    i.WhitelistDatesT.Get(ctx),
					HideCalendarBool:   i.HideCalendarBool.Get(ctx),
					DisableMobileBool:  i.DisableMobileBool.Get(ctx),
					HourIncrementInt:   i.HourIncrementInt.Get(ctx),
					MinuteIncrementInt: i.MinuteIncrementInt.Get(ctx),
					LocationPtr:        i.LocationPtr.Get(ctx),
				},
			}
			dateTimeConcrete.Validate(ctx, dateTimeConcrete.ValueArr, i.UserDefinedRules.GetRuleList(), dateTimeConcrete.GenerateImplicitRules())

			if !dateTimeConcrete.DisabledBool && !dateTimeConcrete.ReadOnlyBool {
				var err error
				dateTimeConcrete.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(
					dateTimeConcrete.BaseFormFieldConcrete, ctx,
				)
				if err != nil {
					return nil, err
				}
				dateTimeConcrete.AttributesMap["hx-trigger"] = "iridium:date-picker-finalized"
			}
			return dateTimeConcrete, nil
		},
	)
}
