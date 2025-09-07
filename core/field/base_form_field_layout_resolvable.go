package field

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseFormFieldLayoutResolvable[Context context.CustomContext] struct {
	BaseFormFieldResolvable[Context]
	Fields  []IFormFieldResolvable[Context]
	Columns util.Resolvable[Context, map[string]int]
}

func NewBaseFormFieldLayoutResolvable[Context context.CustomContext](name string) *BaseFormFieldLayoutResolvable[Context] {
	return &BaseFormFieldLayoutResolvable[Context]{
		BaseFormFieldResolvable: *NewBaseFormFieldResolvable[Context](name),
		Fields:                  make([]IFormFieldResolvable[Context], 0),
		Columns:                 util.Resolvable[Context, map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
	}
}

func (brfl *BaseFormFieldLayoutResolvable[Context]) GetFields() []IFormFieldResolvable[Context] {
	return brfl.Fields
}

func (brfl *BaseFormFieldLayoutResolvable[Context]) GetColumns(context Context) map[string]int {
	return brfl.Columns.Get(context)
}

func (brfl *BaseFormFieldLayoutResolvable[Context]) Resolve(context Context) *BaseFormFieldLayoutConcrete {
	return bootstrap.ResolveToConcreteSafe[*BaseFormFieldLayoutResolvable[Context], *BaseFormFieldLayoutConcrete](
		context.GetWriter(), context.GetRequest(), resolvers.BaseFormFieldLayoutResolver, brfl,
	)
}

func (brfl *BaseFormFieldLayoutResolvable[Context]) Copy() *BaseFormFieldLayoutResolvable[Context] {
	var fields = make([]IFormFieldResolvable[Context], 0)
	for _, field := range brfl.Fields {
		fields = append(fields, field.Copy())
	}

	// Todo - columns may not copy correctly.
	return &BaseFormFieldLayoutResolvable[Context]{
		BaseFormFieldResolvable: brfl.BaseFormFieldResolvable.Copy(),
		Fields:                  fields,
		Columns:                 brfl.Columns,
	}
}
