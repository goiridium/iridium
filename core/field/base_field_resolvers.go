package field

import (
	"net/url"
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
			disabled := ctx.Operation == enum.FormOperationView.String()
			if !disabled {
				disabled = bf.DisabledBool.Get(ctx)
			}
			readOnly := bf.ReadOnlyBool.Get(ctx)
			dehydrated := bf.DehydratedBool.Get(ctx)

			data := ctx.Data
			if (disabled || readOnly) && ctx.TrustedData != nil {
				data = ctx.TrustedData
			}
			currentValue, ok := lookupFieldValue(data, dataPath)
			if !ok || currentValue == nil {
				currentValue = bf.DefaultValueArr.Get(ctx)
			}
			submittedValue, submitted := lookupFieldValue(ctx.SubmittedData, dataPath)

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
				ReadOnlyBool:         readOnly,
				DehydratedBool:       dehydrated,
				SubmittedValueArr:    submittedValue,
				SubmittedBool:        submitted,
				AttributesMap:        attributes,
				InlineBool:           bf.InlineBool.Get(ctx),
				TooltipStr:           bf.TooltipStr.Get(ctx),
				DescriptionStr:       bf.DescriptionStr.Get(ctx),
			}, nil
		},
	)
}

func lookupFieldValue(data url.Values, dataPath string) ([]string, bool) {
	if data == nil {
		return nil, false
	}
	currentValue, ok := data[dataPath]
	if ok && currentValue != nil {
		return currentValue, true
	}
	if !strings.HasSuffix(dataPath, "]") {
		return nil, false
	}
	start := strings.LastIndex(dataPath, "[")
	if start == -1 {
		return nil, false
	}
	baseName := dataPath[:start]
	idxStr := dataPath[start+1 : len(dataPath)-1]
	idx, err := strconv.Atoi(idxStr)
	if err != nil || idx < 0 {
		return nil, false
	}
	baseVals, baseOk := data[baseName]
	if !baseOk || idx >= len(baseVals) {
		return nil, false
	}
	return []string{baseVals[idx]}, true
}
