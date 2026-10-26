package components

import (
	"time"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/types"
)

func RegisterDateTime[T core.Model]() {
	reg[T, time.Time]()
}

func reg[T core.Model, val types.Value]() {
	registerComponentResolverOnce[*TimeResolvable[T, val]](func() {
		registerTimeResolver[T, val]()
	})
}

func registerTimeResolver[T core.Model, val types.Value]() {
	bootstrap.RegisterContextResolver[*TimeResolvable[T, val], *TimeConcrete, *ctxForm.Field[T]](
		resolvers.TimeResolver,
		func(ctx *ctxForm.Field[T], i *TimeResolvable[T, val]) (*TimeConcrete, error) {
			return resolveTime(ctx, i.BaseFormFieldResolvable.Resolve(ctx), i.TimeBlockResolvable, i.UserDefinedRules.GetRules())
		},
	)
}

func resolveTime[C fieldContext](ctx C, base *field.BaseFormFieldConcrete, block *bfield.TimeBlockResolvable[C], rules []rules.IRule) (*TimeConcrete, error) {
	dateTimeConcrete := &TimeConcrete{
		BaseFormFieldConcrete: base,
		TimeBlock: &bfield.TimeBlock{
			ModeConst:          block.ModeConst.Get(ctx),
			CustomConfigMap:    block.CustomConfigMap.Get(ctx),
			DisplayFormatStr:   block.DisplayFormatStr.Get(ctx),
			PrefixIconObj:      block.PrefixIconObj.Get(ctx),
			PostfixIconObj:     block.PostfixIconObj.Get(ctx),
			Time24HrBool:       block.Time24HrBool.Get(ctx),
			HasSecondsBool:     block.HasSecondsBool.Get(ctx),
			WeekNumbersBool:    block.WeekNumbersBool.Get(ctx),
			HasTimeBool:        block.HasTimeBool.Get(ctx),
			DefaultHourInt:     block.DefaultHourInt.Get(ctx),
			DefaultMinuteInt:   block.DefaultMinuteInt.Get(ctx),
			AllowInputBool:     block.AllowInputBool.Get(ctx),
			MaxDateT:           block.MaxDateT.Get(ctx),
			MinDateT:           block.MinDateT.Get(ctx),
			WhitelistDatesT:    block.WhitelistDatesT.Get(ctx),
			HideCalendarBool:   block.HideCalendarBool.Get(ctx),
			NativeMobileBool:   block.NativeMobileBool.Get(ctx),
			HourIncrementInt:   block.HourIncrementInt.Get(ctx),
			MinuteIncrementInt: block.MinuteIncrementInt.Get(ctx),
			LocationPtr:        block.LocationPtr.Get(ctx),
		},
	}
	dateTimeConcrete.Validate(ctx, dateTimeConcrete.ValueArr, rules, dateTimeConcrete.GenerateImplicitRules())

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
}
