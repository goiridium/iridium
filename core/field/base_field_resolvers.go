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
			// Look the value up by data path: this is the field's gorilla-
			// shaped address (e.g. "DeleteAllHDEvents" or "Items[0].Name"),
			// which is also the HTML <input name=…> attribute and the key
			// that ParseTypeToValues emits when encoding the model.
			dataPath := bf.GetDataPathStr()
			currentValue, ok := ctx.Data[dataPath]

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
				DataPathStr:          dataPath,
				TreePathStr:          bf.GetTreePathStr(),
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
