package columns

import (
	stdcontext "context"
	"reflect"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/internal/format"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/tools"
)

// optionsSetting is a text or badge column's Options.
type optionsSetting = tools.Resolvable[*ctxdriver.Column, collections.IOrderedMap[string, string]]

func setOptions(field *optionsSetting, options []collections.Pair[string, string]) {
	tools.SetFieldValue(field, collections.IOrderedMap[string, string](collections.NewOrderedMapFromPairs(options)))
}

func setOptionsFn(field *optionsSetting, fn func(ctx *ctxdriver.Column) ([]collections.Pair[string, string], error)) {
	tools.SetFieldCallback(field, "OptionsFn", tools.MapFn(fn, func(options []collections.Pair[string, string]) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(options)
	}))
}

// resolveLabels returns what col shows in place of its values this request:
// the labels of its options, and the word for a model's bool unless a state
// callback maps it.
func resolveLabels[T core.Model](ctx *ctxdriver.Column, col *column.ColumnResolvable[T], options *optionsSetting) format.Labels {
	return format.Labels{
		OptionsMap: options.Get(ctx),
		BoolBool:   col.StateCallbackFn == nil && fieldutil.HoldsBool(reflect.TypeFor[T](), col.Key),
	}
}

// labelledCellAttributes returns the attributes of a cell that shows its value
// by labels: a click copies the label it shows.
func labelledCellAttributes(cell column.Cell, labels format.Labels, contexts []stdcontext.Context) templ.Attributes {
	if len(contexts) > 0 {
		if label, ok := labels.Label(contexts[0], cell.ValueStr); ok {
			cell.ValueStr = label
		}
	}
	return cell.GetCellAttributes(contexts...)
}
