package field

import (
	"strconv"
	"strings"

	"github.com/a-h/templ"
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

			// If the direct lookup missed, check whether the data path is an
			// indexed array field (e.g. "appointment[1]"). During the fill lifecycle
			// the model encoder emits the base key with multiple values
			// ("appointment" = ["a","b"]) rather than per-index keys, so we need to
			// extract the value at the declared index from that slice.
			if (!ok || currentValue == nil) && strings.HasSuffix(dataPath, "]") {
				if start := strings.LastIndex(dataPath, "["); start != -1 {
					baseName := dataPath[:start]
					idxStr := dataPath[start+1 : len(dataPath)-1]
					if idx, err := strconv.Atoi(idxStr); err == nil && idx >= 0 {
						if baseVals, baseOk := ctx.Data[baseName]; baseOk && idx < len(baseVals) {
							currentValue = []string{baseVals[idx]}
							ok = true
						}
					}
				}
			}

			if !ok || currentValue == nil {
				currentValue = bf.DefaultValueArr.Get(ctx)
				ok = true
			}

			// Derive disabled based on operation
			disabled := ctx.Operation == enum.FormOperationView.String()
			if !disabled {
				disabled = bf.DisabledBool.Get(ctx)
			}
			attributes := bf.AttributesMap.Get(ctx)
			if attributes == nil {
				attributes = templ.Attributes{}
			}
			if bf.BroadcastBool.Get(ctx) {
				attributes["data-broadcast"] = "true"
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
				AttributesMap:        attributes,
				InlineBool:           bf.InlineBool.Get(ctx),
				TooltipStr:           bf.TooltipStr.Get(ctx),
				DescriptionStr:       bf.DescriptionStr.Get(ctx),
			}, nil
		},
	)
}
