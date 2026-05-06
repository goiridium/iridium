package repeater

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/tools"
)

type RepeaterCardResolvable[T any] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	ReorderableBool   tools.Resolvable[*ctxForm.Field[T], bool]
	DeleteableBool    tools.Resolvable[*ctxForm.Field[T], bool]
	DuplicateableBool tools.Resolvable[*ctxForm.Field[T], bool]
	CollapsableBool   tools.Resolvable[*ctxForm.Field[T], bool]
	Index             int
	// RepeaterNameStr is the name of the parent repeater (e.g. "Nested").
	// The card uses it on the front-end to scope its hidden Order[] input
	// without having to walk the DOM.
	RepeaterNameStr string
}

func NewRepeaterCardResolvable[T any](name string) *RepeaterCardResolvable[T] {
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
