package layout

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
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

func (rg *SectionResolvable[T]) SetFields(fields ...field.IFormFieldResolvable[T]) *SectionResolvable[T] {
	rg.Fields = fields
	return rg
}

func (rg *SectionResolvable[T]) SetFixedColumns(columns int) *SectionResolvable[T] {
	rg.BaseFormFieldLayoutResolvable.Columns = util.Resolvable[*context.FieldContext[T], map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

// Interface Setters
func (rg *SectionResolvable[T]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	for _, field := range rg.Fields {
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

func (rg *SectionResolvable[T]) Resolve(context *context.FieldContext[T]) field.IFormField {
	return bootstrap.ResolveToConcreteSafe[*SectionResolvable[T], *SectionConcrete](
		context.GetWriter(), context.GetRequest(), "section_resolver", rg,
	)
}
