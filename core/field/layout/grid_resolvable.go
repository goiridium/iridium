package layout

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/traits"
	"github.com/iridiumgo/iridium/core/util"
)

type GridResolvable[T any] struct {
	field.BaseFormFieldLayoutResolvable[T]
}

// Form Hooks

func (rg *GridResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *GridResolvable[T] {
	rg.AfterStateHydratedFn = fn
	return rg
}

func (rg *GridResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *GridResolvable[T] {
	rg.AfterStateUpdatedFn = fn
	return rg
}

func (rg *GridResolvable[T]) AfterStateDehydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *GridResolvable[T] {
	// TODO implement me
	panic("implement me")
}

func (rg *GridResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	// TODO implement me
	return rg.AfterStateHydratedFn
}

func (rg *GridResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return rg.AfterStateUpdatedFn
}

// Setters

func NewGridResolvable[T any](name string) *GridResolvable[T] {
	return &GridResolvable[T]{
		BaseFormFieldLayoutResolvable: *field.NewBaseFormFieldLayoutResolvable[T](name),
	}
}

func (rg *GridResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *GridResolvable[T] {
	rg.SchemaArr = fields
	return rg
}

func (rg *GridResolvable[T]) SetFixedColumns(columns int) *GridResolvable[T] {
	rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr = util.Resolvable[*context.FieldContext[T], map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

func (rg *GridResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// Interface Setters
func (rg *GridResolvable[T]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	for _, field := range rg.SchemaArr {
		field.ISetFormRoute(fn)
	}
}

func (rg *GridResolvable[T]) ISetPrefixKey(value string) {
	rg.Name = value + "+" + rg.Name
}

// Other
func (rg *GridResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &GridResolvable[T]{
		BaseFormFieldLayoutResolvable: *rg.BaseFormFieldLayoutResolvable.Copy(),
	}
}

func (rg *GridResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*GridResolvable[T], *GridConcrete, *context.FieldContext[T]](
		ctx, resolvers.GridResolver, rg,
	)
}
