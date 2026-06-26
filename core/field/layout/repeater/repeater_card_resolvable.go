package repeater

import (
	"fmt"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/tools"
)

// RepeaterCardResolvable wraps one row of a repeater. It's the only
// data-shaping layout in the framework; every other layout type
// (FormTabs, FormFieldSet, FormCard, FormWizard, etc.) is presentational
// and contributes only to the tree path. The card sets DataSegmentStr
// to "<RepeaterName>[<Index>]" at construction time, which is what
// gorilla/form needs to round-trip a slice element on the model.
type RepeaterCardResolvable[T any] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	ReorderableBool   tools.Resolvable[*ctxForm.Field[T], bool]
	DeleteableBool    tools.Resolvable[*ctxForm.Field[T], bool]
	DuplicateableBool tools.Resolvable[*ctxForm.Field[T], bool]
	CollapsableBool   tools.Resolvable[*ctxForm.Field[T], bool]
	Index             int
	// RepeaterNameStr is the name of the parent repeater (e.g. "Nested").
	// The card uses it on the front-end to scope its hidden Order[] input
	// without having to walk the DOM. Also used by SetCardPosition to
	// stamp the "<RepeaterName>[<Index>]" data segment.
	RepeaterNameStr string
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
		DeleteableBool:                rcr.DeleteableBool,
		DuplicateableBool:             rcr.DuplicateableBool,
		CollapsableBool:               rcr.CollapsableBool,
		Index:                         rcr.Index,
		RepeaterNameStr:               rcr.RepeaterNameStr,
	}
}

func (rcr *RepeaterCardResolvable[T]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	return bootstrap.MustResolveConcreteWithContext[*RepeaterCardResolvable[T], *RepeaterCardConcrete, *ctxForm.Field[T]](
		ctx, resolvers.RepeaterCardResolver, rcr,
	)
}

func (rcr *RepeaterCardResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *RepeaterCardResolvable[T] {
	rcr.SetSchemaArr(fields)
	return rcr
}
