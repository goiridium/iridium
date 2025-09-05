package layout

import (
	"net/http"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type SectionResolvable[M any, Context context.FieldContext[M]] struct {
	field.BaseFormFieldLayoutResolvable[M, context.FieldContext[M]]
}

// Form Hooks

func (rg *SectionResolvable[M, Context]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *SectionResolvable[M, Context] {
	rg.AfterStateHydratedFn = fn
	return rg
}

func (rg *SectionResolvable[M, Context]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *SectionResolvable[M, Context] {
	rg.AfterStateUpdatedFn = fn
	return rg
}

func (rg *SectionResolvable[M, Context]) AfterStateDehydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *SectionResolvable[M, Context] {
	// TODO implement me
	panic("implement me")
}

func (rg *SectionResolvable[M, Context]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	// TODO implement me
	return rg.AfterStateHydratedFn
}

func (rg *SectionResolvable[M, Context]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return rg.AfterStateUpdatedFn
}

// Setters

func NewSectionResolvable[M any](name string) *SectionResolvable[M, context.FieldContext[M]] {
	return &SectionResolvable[M, context.FieldContext[M]]{
		BaseFormFieldLayoutResolvable: *field.NewBaseFormFieldLayoutResolvable[M, context.FieldContext[M]](name),
	}
}

func (rg *SectionResolvable[M, Context]) SetFields(fields ...field.IFormFieldResolvable[context.FieldContext[M]]) *SectionResolvable[M, Context] {
	rg.Fields = fields
	return rg
}

func (rg *SectionResolvable[M, Context]) SetFixedColumns(columns int) *SectionResolvable[M, Context] {
	rg.BaseFormFieldLayoutResolvable.Columns = util.Resolvable[context.FieldContext[M], map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

// Interface Setters
func (rg *SectionResolvable[M, Context]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	for _, field := range rg.Fields {
		field.ISetFormRoute(fn)
	}
}

func (rg *SectionResolvable[M, Context]) ISetPrefixKey(value string) {
	rg.Name = value + "+" + rg.Name
}

// Other
func (rg *SectionResolvable[M, Context]) Copy() field.IFormFieldResolvable[context.FieldContext[M]] {
	return &SectionResolvable[M, Context]{
		BaseFormFieldLayoutResolvable: *rg.BaseFormFieldLayoutResolvable.Copy(),
	}
}

func (rg *SectionResolvable[M, Context]) Resolve(context *context.FieldContext[M]) field.IFormField {
	return &SectionConcrete{
		BaseFormFieldLayoutConcrete: rg.BaseFormFieldLayoutResolvable.Resolve(context),
	}
}
