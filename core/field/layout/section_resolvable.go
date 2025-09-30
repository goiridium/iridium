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

type SectionResolvable[T any] struct {
	field.BaseFormFieldLayoutResolvable[T]
}

// Form Hooks

func (rg *SectionResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *SectionResolvable[T] {
	rg.AfterStateHydratedFn = fn
	return rg
}

func (rg *SectionResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *SectionResolvable[T] {
	rg.AfterStateUpdatedFn = fn
	return rg
}

func (rg *SectionResolvable[T]) AfterStateDehydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *SectionResolvable[T] {
	// TODO implement me
	panic("implement me")
}

func (rg *SectionResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	// TODO implement me
	return rg.AfterStateHydratedFn
}

func (rg *SectionResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return rg.AfterStateUpdatedFn
}

// Setters

func NewSectionResolvable[T any](name string) *SectionResolvable[T] {
	return &SectionResolvable[T]{
		BaseFormFieldLayoutResolvable: *field.NewBaseFormFieldLayoutResolvable[T](name),
	}
}

func (rg *SectionResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *SectionResolvable[T] {
	rg.SchemaArr = fields
	return rg
}

func (rg *SectionResolvable[T]) SchemaColumns(columns int) *SectionResolvable[T] {
	util.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, map[string]int{"xs": columns})
	return rg
}

func (rg *SectionResolvable[T]) ColumnsFixed(columns int) *SectionResolvable[T] {
	util.SetFieldValue(&rg.ColumnSpanMap, map[string]int{"xs": columns})
	return rg
}

func (rg *SectionResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// Interface Setters
func (rg *SectionResolvable[T]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	for _, field := range rg.SchemaArr {
		field.ISetFormRoute(fn)
	}
}

func (rg *SectionResolvable[T]) ISetPrefixKey(value string) {
	rg.Name = value + "+" + rg.Name
}

// Other
func (rg *SectionResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &SectionResolvable[T]{
		BaseFormFieldLayoutResolvable: *rg.BaseFormFieldLayoutResolvable.Copy(),
	}
}

func (rg *SectionResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*SectionResolvable[T], *SectionConcrete, *context.FieldContext[T]](
		ctx, resolvers.SectionResolver, rg,
	)
}
