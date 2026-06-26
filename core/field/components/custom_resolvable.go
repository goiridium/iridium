package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/tools"
)

type CustomResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	TemplComponent tools.Resolvable[*ctxForm.Field[T], templ.Component]
}

func NewCustomResolvable[T core.Model](name string) *CustomResolvable[T] {
	RegisterCustomResolvers[T]()
	return &CustomResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
	}
}

// Local Setters

func (cr *CustomResolvable[T]) Component(templ templ.Component) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.TemplComponent, templ)
	return cr
}

func (cr *CustomResolvable[T]) ComponentFn(fn func(ctx *ctxForm.Field[T]) templ.Component) *CustomResolvable[T] {
	tools.SetFieldValue(&cr.TemplComponent, fn)
	return cr
}

// Form hooks

func (ir *CustomResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)) *CustomResolvable[T] {
	ir.MutateStateBeforeFillFn = fn
	return ir

}

func (ir *CustomResolvable[T]) GetAfterStateFilled() func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	return ir.MutateStateBeforeFillFn
}

// FormatStateUsing formats this field's rendered state each time it resolves.
// It is presentation-only and does not mutate the form's submitted data.
func (ir *CustomResolvable[T]) FormatStateUsing(fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)) *CustomResolvable[T] {
	ir.FormatStateUsingFn = fn
	return ir
}

func (ir *CustomResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)) *CustomResolvable[T] {
	ir.AfterStateUpdatedFn = fn
	return ir
}

func (ir *CustomResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *ctxForm.Field[T]) ([]string, error) {
	return ir.AfterStateUpdatedFn
}

// Copy

func (ir *CustomResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &CustomResolvable[T]{
		BaseFormFieldResolvable: ir.BaseFormFieldResolvable.Copy(),
		TemplComponent:          ir.TemplComponent,
	}
}

func (ir *CustomResolvable[T]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	return bootstrap.MustResolveConcreteWithContext[*CustomResolvable[T], *CustomConcrete, *ctxForm.Field[T]](
		ctx, resolvers.CustomResolver, ir,
	)
}
