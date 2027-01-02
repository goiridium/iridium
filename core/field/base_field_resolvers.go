package field

import (
	"maps"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/internal/registry"
)

// RegisterBaseFieldResolver wires default resolvers for base fields and validation.
func RegisterBaseFieldResolver[T core.Model]() {
	registerFieldResolverOnce[*BaseFieldResolvable[T]](func() {
		registerBaseFieldResolver[T]()
	})
}

func registerBaseFieldResolver[T core.Model]() {
	// Base field -> concrete (context-aware, typed)
	registry.RegisterContextResolver[*BaseFieldResolvable[T], *BaseFieldConcrete, *ctxform.Field[T]](
		resolvers.BaseFieldResolver,
		func(ctx *ctxform.Field[T], bf *BaseFieldResolvable[T]) (*BaseFieldConcrete, error) {
			return resolveBaseField(ctx, ctx.Operation, ctx.FieldIDPrefixStr, bf.FieldNode(), &bf.fieldOptions, bf.ImplicitRulesBool)
		},
	)
}

// fieldContext is a field's context, *ctxform.Field[T], as the code every
// model shares uses it.
type fieldContext interface {
	ctxbase.CustomContext
	FormValues() url.Values
	InitializeStateValue(path string, value formstate.Value) (bool, error)
	StatePointer() *formstate.State
	StoredRecord() any
}

func resolveBaseField[C fieldContext](ctx C, operation, idPrefix string, node *FieldNode, o *fieldOptions[C], implicitRules bool) (*BaseFieldConcrete, error) {
	// Look the value up by data path: this is the field's gorilla-
	// shaped address (e.g. "DeleteAllHDEvents" or "Items[0].Name"),
	// which is also the HTML <input name=…> attribute and the key
	// that ParseTypeToValues emits when encoding the model.
	dataPath := node.DataPath()
	disabled := operation == enum.FormOperationView.String()
	if !disabled {
		disabled = o.DisabledBool.Get(ctx)
	}
	readOnly := o.ReadOnlyBool.Get(ctx)
	dehydrated := o.DehydratedBool.Get(ctx)

	// A default is for a value that was never stored or answered: over a stored
	// empty one, saving any other field would write it, and over an empty answer
	// the rules would check it while the save stores nothing.
	var defaultValue []string
	if !recordHasField(ctx.StoredRecord(), ctx.StatePointer(), dataPath) && !answeredEmpty(ctx.StatePointer(), dataPath) {
		defaultValue = o.DefaultValueArr.Get(ctx)
	}
	currentValue, ok := lookupFieldValue(ctx.FormValues(), dataPath)
	if !ok || currentValue == nil {
		currentValue = defaultValue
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
	attributes := maps.Clone(o.AttributesMap.Get(ctx))
	if attributes == nil {
		attributes = templ.Attributes{}
	}
	if o.BroadcastBool.Get(ctx) {
		attributes["data-broadcast"] = "true"
	}

	// A field's id comes from its name, so each repeater row rendered
	// the same ids and every row's label pointed at the first row.
	// The data path (Items[1].Name) is unique within the form. A layout
	// adds no segment to it: the path is its parent's, which every layout
	// there shares, so it keeps the id of its name. The form's prefix makes
	// the id unique in a page with several forms. An id the app set stays.
	id := node.IDStr
	if id == fieldutil.SanitizeNameToID(node.Name) {
		if node.DataSegmentStr != "" {
			id = fieldutil.SanitizeNameToID(dataPath)
		}
		id = idPrefix + id
	}

	// Note: Validation checking is done a level below this in the specific components resolver.
	// This is in order to have access to implicit rules which aren't avaliable at the base layer.
	return &BaseFieldConcrete{
		IDStr:                id,
		IDPrefixStr:          idPrefix,
		NameStr:              node.Name,
		DataPathStr:          dataPath,
		TreePathStr:          node.TreePath(),
		ImplicitRulesBool:    implicitRules,
		HiddenBool:           o.HiddenBool.Get(ctx),
		RequiredBool:         o.RequiredBool.Get(ctx),
		HideRequiredBool:     o.HideRequiredBool.Get(ctx),
		ValidationMessageArr: []string{},
		FailedValidationBool: false,
		ValueArr:             currentValue,
		LabelStr:             o.LabelStr.Get(ctx),
		ColumnSpanMap:        o.ColumnSpanMap.Get(ctx),
		DefaultValueArr:      defaultValue,
		DisabledBool:         disabled,
		ReadOnlyBool:         readOnly,
		StateRetainedBool:    o.StateRetainedBool.Get(ctx),
		DehydratedBool:       dehydrated,
		AttributesMap:        attributes,
		InlineBool:           o.InlineBool.Get(ctx),
		TooltipStr:           o.TooltipStr.Get(ctx),
		DescriptionStr:       o.DescriptionStr.Get(ctx),
	}, nil
}

// recordHasField reports whether the field at dataPath is one of record's own,
// empty or not. A repeater row added since the record was loaded isn't.
func recordHasField(record any, state *formstate.State, dataPath string) bool {
	if record == nil || dataPath == "" {
		return false
	}
	if _, ok := fieldutil.ModelFieldType(reflect.TypeOf(record), dataPath); !ok {
		return false
	}
	for open, char := range dataPath {
		if char != '[' {
			continue
		}
		length := strings.Index(dataPath[open:], "]")
		if length < 0 {
			return false
		}
		end := open + length
		rows, tracked := state.Collection(dataPath[:open])
		if !tracked {
			if _, stored := fieldutil.ModelValue(record, dataPath[:end+1]); !stored {
				return false
			}
			continue
		}
		index, err := strconv.Atoi(dataPath[open+1 : end])
		if err != nil || index < 0 || index >= rows.Len() {
			return false
		}
		if _, stored := state.ItemOrigin(rows.ItemIDs[index]); !stored {
			return false
		}
	}
	return true
}

// answeredEmpty reports whether the draft holds an empty answer for the field at
// dataPath: a select, radio or colour left out of a request, or a field that was
// cleared. The form values don't tell it from a field without an answer.
func answeredEmpty(state *formstate.State, dataPath string) bool {
	answer, held := state.Get(dataPath)
	return held && answer.IsPresent() && len(answer.Values()) == 0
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
