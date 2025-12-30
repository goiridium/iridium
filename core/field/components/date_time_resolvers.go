package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/attributes"
)

func RegisterDateTime[T core.Model]() {
	bootstrap.RegisterContextResolver[*DateTimeResolvable[T], *DateTimeConcrete, *iridiumContext.FieldContext[T]](
		resolvers.DateSelectorResolver,
		func(ctx *iridiumContext.FieldContext[T], i *DateTimeResolvable[T]) (*DateTimeConcrete, error) {
			dateTimeConcrete := &DateTimeConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				DateTimeBlock: &field.DateTimeBlock{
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
					HideCalendarBool:   i.HideCalendarBool.Get(ctx),
					DisableMobileBool:  i.DisableMobileBool.Get(ctx),
					HourIncrementInt:   i.HourIncrementInt.Get(ctx),
					MinuteIncrementInt: i.MinuteIncrementInt.Get(ctx),
				},
			}
			if !dateTimeConcrete.DisabledBool && !dateTimeConcrete.ReadOnlyBool {
				var err error
				dateTimeConcrete.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(
					dateTimeConcrete.BaseFormFieldConcrete, ctx,
				)
				if err != nil {
					return nil, err
				}
			}
			return dateTimeConcrete, nil
		},
	)
}
