package repeater

import (
	"fmt"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

// RepeaterCardResolvable wraps one row of a repeater. It's the only
// data-shaping layout in the framework; every other layout type
// (FormTabs, FormFieldSet, FormCard, FormWizard, etc.) is presentational
// and contributes only to the tree path. The card sets DataSegmentStr
// to "<RepeaterName>[<Index>]" at construction time, which is what
// gorilla/form needs to round-trip a slice element on the model.
type RepeaterCardResolvable[T any] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	ReorderableBool tools.Resolvable[*ctxForm.Field[T], bool]
	DeletableBool   tools.Resolvable[*ctxForm.Field[T], bool]
	DuplicableBool  tools.Resolvable[*ctxForm.Field[T], bool]
	CollapsibleBool tools.Resolvable[*ctxForm.Field[T], bool]
	Index           int
	// RepeaterNameStr is the name of the parent repeater (e.g. "Nested").
	// The front-end uses it to scope structural commands without walking the
	// DOM. SetCardPosition also stamps the "<RepeaterName>[<Index>]" data
	// segment onto descendants.
	RepeaterNameStr string
	ItemIDStr       string
}

// SetCardPosition records this card's slot inside the parent repeater
// and stamps the data segment ("<RepeaterName>[<Index>]") onto the
// underlying layout struct. The data segment is what gets injected
// into descendants' data paths so a child input named "Name" in card 0
// of repeater "Items" ends up with HTML name "Items[0].Name".
func (rcr *RepeaterCardResolvable[T]) SetCardPosition(repeaterName string, index int) {
	rcr.RepeaterNameStr = repeaterName
	rcr.Index = index
	rcr.DataSegmentStr = fmt.Sprintf("%s[%d]", repeaterName, index)
}

func NewRepeaterCardResolvable[T any](name string) *RepeaterCardResolvable[T] {
	RegisterRepeaterCardResolvers[T]()
	return &RepeaterCardResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
	}
}

func (rcr *RepeaterCardResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &RepeaterCardResolvable[T]{
		BaseFormFieldLayoutResolvable: rcr.BaseFormFieldLayoutResolvable.Copy(),
		ReorderableBool:               rcr.ReorderableBool,
		DeletableBool:                 rcr.DeletableBool,
		DuplicableBool:                rcr.DuplicableBool,
		CollapsibleBool:               rcr.CollapsibleBool,
		Index:                         rcr.Index,
		RepeaterNameStr:               rcr.RepeaterNameStr,
		ItemIDStr:                     rcr.ItemIDStr,
	}
}

func (rcr *RepeaterCardResolvable[T]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	return registry.MustResolveConcreteWithContext[*RepeaterCardResolvable[T], *RepeaterCardConcrete, *ctxForm.Field[T]](
		ctx, resolvers.RepeaterCardResolver, rcr,
	)
}

func (rcr *RepeaterCardResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *RepeaterCardResolvable[T] {
	rcr.SetSchemaArr(fields)
	return rcr
}

func (rcr *RepeaterCardResolvable[T]) SetCardItemID(itemID string) {
	rcr.ItemIDStr = itemID
}
