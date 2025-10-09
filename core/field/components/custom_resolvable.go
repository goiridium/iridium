package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/traits"
	"github.com/iridiumgo/iridium/core/util"
)

type CustomResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	TemplComponent util.Resolvable[*context.FieldContext[T], templ.Component]
}

func NewCustomResolvable[T any](name string) *CustomResolvable[T] {
	return &CustomResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
	}
}

// Local Setters

func (cr *CustomResolvable[T]) Component(templ templ.Component) *CustomResolvable[T] {
	util.SetFieldValue(&cr.TemplComponent, templ)
	return cr
}

func (cr *CustomResolvable[T]) ComponentFn(fn func(ctx *context.FieldContext[T]) templ.Component) *CustomResolvable[T] {
	util.SetFieldValue(&cr.TemplComponent, fn)
	return cr
}

// Form hooks

func (ir *CustomResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *CustomResolvable[T] {
	ir.AfterStateHydratedFn = fn
	return ir

}

func (ir *CustomResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return ir.AfterStateHydratedFn
}

func (ir *CustomResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *CustomResolvable[T] {
	ir.AfterStateUpdatedFn = fn
	return ir
}

func (ir *CustomResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return ir.AfterStateUpdatedFn
}

func (ir *CustomResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// Copy

func (ir *CustomResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &CustomResolvable[T]{
		BaseFormFieldResolvable: ir.BaseFormFieldResolvable.Copy(),
		TemplComponent:          ir.TemplComponent,
	}
}

func (ir *CustomResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*CustomResolvable[T], *CustomConcrete, *context.FieldContext[T]](
		ctx, resolvers.CustomResolver, ir,
	)
}
