package layout

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/util"
)

type RepeaterResolvable[T core.Model] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	ReorderableBool   util.Resolvable[*ctxPage.FieldContext[T], bool]
	DeleteableBool    util.Resolvable[*ctxPage.FieldContext[T], bool]
	DuplicateableBool util.Resolvable[*ctxPage.FieldContext[T], bool]
	CollapsableBool   util.Resolvable[*ctxPage.FieldContext[T], bool]
}

func NewRepeaterResolvable[T core.Model](name string) *RepeaterResolvable[T] {
	return &RepeaterResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
	}
}

func (rr *RepeaterResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &RepeaterResolvable[T]{
		BaseFormFieldLayoutResolvable: rr.BaseFormFieldResolvable.Copy(),
		ReorderableBool:               rr.ReorderableBool,
		DeleteableBool:                rr.DeleteableBool,
		DuplicateableBool:             rr.DuplicateableBool,
		CollapsableBool:               rr.CollapsableBool,
	}
}

func (rg *RepeaterResolvable[T]) Resolve(ctx *ctxPage.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*RepeaterResolvable[T], *RepeaterConcrete, *ctxPage.FieldContext[T]](
		ctx, resolvers.CardResolver, rg,
	)
}
