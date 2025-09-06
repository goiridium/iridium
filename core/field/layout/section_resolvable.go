package layout

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type SectionResolvable[Context context.CustomContext] struct {
	field.BaseFormFieldLayoutResolvable[Context]
}

// Form Hooks

func (rg *SectionResolvable[Context]) AfterStateHydrated(fn func(state []string, ctx Context) ([]string, error)) *SectionResolvable[Context] {
	rg.AfterStateHydratedFn = fn
	return rg
}

func (rg *SectionResolvable[Context]) AfterStateUpdated(fn func(state []string, ctx Context) ([]string, error)) *SectionResolvable[Context] {
	rg.AfterStateUpdatedFn = fn
	return rg
}

func (rg *SectionResolvable[Context]) AfterStateDehydrated(fn func(state []string, ctx Context) ([]string, error)) *SectionResolvable[Context] {
	// TODO implement me
	panic("implement me")
}

func (rg *SectionResolvable[Context]) GetAfterStateHydrated() func(state []string, ctx Context) ([]string, error) {
	// TODO implement me
	return rg.AfterStateHydratedFn
}

func (rg *SectionResolvable[Context]) GetAfterStateUpdated() func(state []string, ctx Context) ([]string, error) {
	return rg.AfterStateUpdatedFn
}

// Setters

func NewSectionResolvable[Context context.CustomContext](name string) *SectionResolvable[Context] {
	return &SectionResolvable[Context]{
		BaseFormFieldLayoutResolvable: *field.NewBaseFormFieldLayoutResolvable[Context](name),
	}
}

func (rg *SectionResolvable[Context]) SetFields(fields ...field.IFormFieldResolvable[Context]) *SectionResolvable[Context] {
	rg.Fields = fields
	return rg
}

func (rg *SectionResolvable[Context]) SetFixedColumns(columns int) *SectionResolvable[Context] {
	rg.BaseFormFieldLayoutResolvable.Columns = util.Resolvable[Context, map[string]int]{StaticValue: map[string]int{"xs": columns}, IsStatic: true}
	return rg
}

// Interface Setters
func (rg *SectionResolvable[Context]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	for _, field := range rg.Fields {
		field.ISetFormRoute(fn)
	}
}

func (rg *SectionResolvable[Context]) ISetPrefixKey(value string) {
	rg.Name = value + "+" + rg.Name
}

// Other
func (rg *SectionResolvable[Context]) Copy() field.IFormFieldResolvable[Context] {
	return &SectionResolvable[Context]{
		BaseFormFieldLayoutResolvable: *rg.BaseFormFieldLayoutResolvable.Copy(),
	}
}

func (rg *SectionResolvable[Context]) Resolve(context Context) field.IFormField {
	return bootstrap.ResolveToConcreteSafe[*SectionResolvable[Context], *SectionConcrete](
		context.GetWriter(), context.GetRequest(), "section_resolver", rg,
	)
}
