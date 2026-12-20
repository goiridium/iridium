package fields

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/attributes"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterDateTime[T core.Model]() {
	reg[T]()
}

func reg[T core.Model]() {
	registerComponentResolverOnce[*TimeResolvable[T]](func() {
		registerTimeResolver[T]()
	})
}

func registerTimeResolver[T core.Model]() {
	registry.RegisterContextResolver[*TimeResolvable[T], *TimeConcrete, *ctxform.Field[T]](
		resolvers.TimeResolver,
		func(ctx *ctxform.Field[T], i *TimeResolvable[T]) (*TimeConcrete, error) {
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
			AppLocationPtr:     ctxbase.ConfigFor(ctx).GetLocation(),
		},
	}
	dateTimeConcrete.Validate(ctx.Rule(), dateTimeConcrete.ValueArr, rules, dateTimeConcrete.GenerateImplicitRules())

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
