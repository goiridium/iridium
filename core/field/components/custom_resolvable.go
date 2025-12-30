package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxPage"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/util"
)

type CustomResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	TemplComponent util.Resolvable[*ctxPage.FieldContext[T], templ.Component]
}

func NewCustomResolvable[T core.Model](name string) *CustomResolvable[T] {
	return &CustomResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
	}
}

// Local Setters

func (cr *CustomResolvable[T]) Component(templ templ.Component) *CustomResolvable[T] {
	util.SetFieldValue(&cr.TemplComponent, templ)
	return cr
}

func (cr *CustomResolvable[T]) ComponentFn(fn func(ctx *ctxPage.FieldContext[T]) templ.Component) *CustomResolvable[T] {
	util.SetFieldValue(&cr.TemplComponent, fn)
	return cr
}

// Form hooks

func (ir *CustomResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *ctxPage.FieldContext[T]) ([]string, error)) *CustomResolvable[T] {
	ir.MutateStateBeforeFillFn = fn
	return ir

}

func (ir *CustomResolvable[T]) GetAfterStateFilled() func(state []string, ctx *ctxPage.FieldContext[T]) ([]string, error) {
	return ir.MutateStateBeforeFillFn
}

func (ir *CustomResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *ctxPage.FieldContext[T]) ([]string, error)) *CustomResolvable[T] {
	ir.AfterStateUpdatedFn = fn
	return ir
}

func (ir *CustomResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *ctxPage.FieldContext[T]) ([]string, error) {
	return ir.AfterStateUpdatedFn
}

// Copy

func (ir *CustomResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &CustomResolvable[T]{
		BaseFormFieldResolvable: ir.BaseFormFieldResolvable.Copy(),
		TemplComponent:          ir.TemplComponent,
	}
}

func (ir *CustomResolvable[T]) Resolve(ctx *ctxPage.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*CustomResolvable[T], *CustomConcrete, *ctxPage.FieldContext[T]](
		ctx, resolvers.CustomResolver, ir,
	)
}
