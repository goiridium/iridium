package repeater

import (
	"fmt"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxform"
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
	ReorderableBool tools.Resolvable[*ctxform.Field[T], bool]
	DeletableBool   tools.Resolvable[*ctxform.Field[T], bool]
	DuplicableBool  tools.Resolvable[*ctxform.Field[T], bool]
	CollapsibleBool tools.Resolvable[*ctxform.Field[T], bool]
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

func NewRepeaterCard[T any](name string) *RepeaterCardResolvable[T] {
	RegisterRepeaterCardResolvers[T]()
	return &RepeaterCardResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
	}
}

// newRow builds the card of the row at index of the repeater (or key-value
// field) at parent. The repeater decides what may be done with its rows: its
// callbacks read other fields from the repeater's place in the form, not from
// inside a row. So the card allows everything, and RepeaterConcrete.SetFields
// narrows that to the repeater's answers.
//
// The card is planted under the repeater before its schema is attached: the
// fields then derive their paths from a card that knows its place.
func newRow[T any](parent *field.FieldNode, repeaterName string, index int, itemID string) *RepeaterCardResolvable[T] {
	card := NewRepeaterCard[T](fmt.Sprintf("[%d]", index))
	card.SetCardPosition(repeaterName, index)
	card.SetCardItemID(itemID)
	tools.SetFieldValue(&card.ReorderableBool, true)
	tools.SetFieldValue(&card.DeletableBool, true)
	tools.SetFieldValue(&card.DuplicableBool, true)
	tools.SetFieldValue(&card.CollapsibleBool, true)
	card.FieldNode().SetParent(parent)
	return card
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

func (rcr *RepeaterCardResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return registry.MustResolveConcreteWithContext[*RepeaterCardResolvable[T], *RepeaterCardConcrete, *ctxform.Field[T]](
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
