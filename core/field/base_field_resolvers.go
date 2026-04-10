package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
)

// RegisterBaseFieldResolver wires default resolvers for base fields and validation.
func RegisterBaseFieldResolver[T core.Model]() {
	// Base field -> concrete (context-aware, typed)
	bootstrap.RegisterContextResolver[*BaseFieldResolvable[T], *BaseFieldConcrete, *ctxForm.Field[T]](
		resolvers.BaseFieldResolver,
		func(ctx *ctxForm.Field[T], bf *BaseFieldResolvable[T]) (*BaseFieldConcrete, error) {
			// Either check the value provided by the model
			currentValue, ok := ctx.Data[bf.GetName()] // TODO - I think we need to build a proper Data value
			// from the user model. This is required to load back in model data. However, it ends up being ""
			// for some reason when using a repeater... Perhaps this doesnt need a change but should investigate.

			// Or check the form path to get it from the request.
			if currentValue == nil {
				currentValue, ok = ctx.Data[bf.GetFormPathNameStr()]
			}

			if !ok || currentValue == nil {
				currentValue = bf.DefaultValueArr.Get(ctx)
				ok = true
			}

			// Derive disabled based on operation
			disabled := ctx.Operation == enum.FormOperationView
			if !disabled {
				disabled = bf.DisabledBool.Get(ctx)
			}

			// Note: Validation checking is done a level below this in the specific components resolver.
			// This is in order to have access to implicit rules which aren't avaliable at the base layer.
			return &BaseFieldConcrete{
				IDStr:                bf.IDStr,
				NameStr:              bf.Name,
				FormPathNameStr:      bf.FormPathNameStr,
				ImplicitRulesBool:    bf.ImplicitRulesBool,
				HiddenBool:           bf.HiddenBool.Get(ctx),
				RequiredBool:         bf.RequiredBool.Get(ctx),
				ValidationMessageArr: []string{},
				FailedValidationBool: false,
				ValueArr:             currentValue,
				LabelStr:             bf.LabelStr.Get(ctx),
				ColumnSpanMap:        bf.ColumnSpanMap.Get(ctx),
				DefaultValueArr:      bf.DefaultValueArr.Get(ctx),
				DisabledBool:         disabled,
				ReadOnlyBool:         bf.ReadOnlyBool.Get(ctx),
				AttributesMap:        bf.AttributesMap.Get(ctx),
				InlineBool:           bf.InlineBool.Get(ctx),
				TooltipStr:           bf.TooltipStr.Get(ctx),
				DescriptionStr:       bf.DescriptionStr.Get(ctx),
			}, nil
		},
	)
}
