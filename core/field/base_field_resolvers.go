package field

import (
	"maps"
	"net/url"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/formstate"
)

// RegisterBaseFieldResolver wires default resolvers for base fields and validation.
func RegisterBaseFieldResolver[T core.Model]() {
	registerFieldResolverOnce[*BaseFieldResolvable[T]](func() {
		registerBaseFieldResolver[T]()
	})
}

func registerBaseFieldResolver[T core.Model]() {
	// Base field -> concrete (context-aware, typed)
	bootstrap.RegisterContextResolver[*BaseFieldResolvable[T], *BaseFieldConcrete, *ctxForm.Field[T]](
		resolvers.BaseFieldResolver,
		func(ctx *ctxForm.Field[T], bf *BaseFieldResolvable[T]) (*BaseFieldConcrete, error) {
			// Look the value up by data path: this is the field's gorilla-
			// shaped address (e.g. "DeleteAllHDEvents" or "Items[0].Name"),
			// which is also the HTML <input name=…> attribute and the key
			// that ParseTypeToValues emits when encoding the model.
			dataPath := bf.FieldNode().DataPath()
			disabled := ctx.Operation == enum.FormOperationView.String()
			if !disabled {
				disabled = bf.DisabledBool.Get(ctx)
			}
			readOnly := bf.ReadOnlyBool.Get(ctx)
			dehydrated := bf.DehydratedBool.Get(ctx)

			currentValue, ok := lookupFieldValue(ctx.FormValues(), dataPath)
			if !ok || currentValue == nil {
				currentValue = bf.DefaultValueArr.Get(ctx)
				if dataPath != "" && len(currentValue) > 0 {
					if _, err := ctx.InitializeStateValue(dataPath, formstate.PresentValues(currentValue)); err != nil {
						return nil, err
					}
				}
			}

			// Copy: a static Attributes map (and the empty default every field
			// starts with) is shared by every request, and the concrete owns
			// what it is given - writing into the shared map from concurrent
			// renders is a fatal "concurrent map writes".
			attributes := maps.Clone(bf.AttributesMap.Get(ctx))
			if attributes == nil {
				attributes = templ.Attributes{}
			}
			if bf.BroadcastBool.Get(ctx) {
				attributes["data-broadcast"] = "true"
			}

			// A field's id comes from its name, so each repeater row rendered
			// the same ids and every row's label pointed at the first row.
			// The data path (Items[1].Name) is unique within the form.
			id := bf.IDStr
			if dataPath != "" && id == fieldUtil.SanitizeNameToID(bf.Name) {
				id = fieldUtil.SanitizeNameToID(dataPath)
			}

			// Note: Validation checking is done a level below this in the specific components resolver.
			// This is in order to have access to implicit rules which aren't avaliable at the base layer.
			return &BaseFieldConcrete{
				IDStr:                id,
				NameStr:              bf.Name,
				DataPathStr:          dataPath,
				TreePathStr:          bf.FieldNode().TreePath(),
				ImplicitRulesBool:    bf.ImplicitRulesBool,
				HiddenBool:           bf.HiddenBool.Get(ctx),
				RequiredBool:         bf.RequiredBool.Get(ctx),
				HideRequiredBool:     bf.HideRequiredBool.Get(ctx),
				ValidationMessageArr: []string{},
				FailedValidationBool: false,
				ValueArr:             currentValue,
				LabelStr:             bf.LabelStr.Get(ctx),
				ColumnSpanMap:        bf.ColumnSpanMap.Get(ctx),
				DefaultValueArr:      bf.DefaultValueArr.Get(ctx),
				DisabledBool:         disabled,
				ReadOnlyBool:         readOnly,
				StateRetainedBool:    bf.StateRetainedBool.Get(ctx),
				DehydratedBool:       dehydrated,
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
