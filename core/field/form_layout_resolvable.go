package field

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
)

type BaseResolvableFormFieldLayout[M any, Context context.FieldContext[M]] struct {
	BaseResolvableFormField[M, context.FieldContext[M]]
	Fields  []ResolvableFormField[context.FieldContext[M]]
	Columns util.Resolvable[context.FieldContext[M], map[string]int]
}

func NewBaseResolvableFormFieldLayout[M any, Context context.FieldContext[M]](name string) *BaseResolvableFormFieldLayout[M, Context] {
	return &BaseResolvableFormFieldLayout[M, Context]{
		BaseResolvableFormField: *NewBaseResolvableFormField[M, context.FieldContext[M]](name),
		Fields:                  make([]ResolvableFormField[context.FieldContext[M]], 0),
		Columns:                 util.Resolvable[context.FieldContext[M], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
	}
}

func (brfl *BaseResolvableFormFieldLayout[M, Context]) GetFields() []ResolvableFormField[context.FieldContext[M]] {
	return brfl.Fields
}

func (brfl *BaseResolvableFormFieldLayout[M, Context]) GetColumns(context *context.FieldContext[M]) map[string]int {
	return brfl.Columns.Get(context)
}

func (brfl *BaseResolvableFormFieldLayout[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) BaseConcreteFormFieldLayout {
	var fields = make([]FormField, 0)
	for _, field := range brfl.Fields {
		cpy := field.Copy()
		cpy.ISetPrefixKey(brfl.Name)

		logger.Warn("LMAOOOOOOOOOOO %v", context.Data)
		ff := cpy.Resolve(context, withValidation)
		fields = append(fields, ff)
		logger.Warn("%v", ff.GetValue())
	}
	return BaseConcreteFormFieldLayout{
		BaseConcreteFormField: brfl.BaseResolvableFormField.Resolve(context, withValidation),
		Fields:                fields,
		Columns:               brfl.Columns.Get(context),
	}
}

func (brfl *BaseResolvableFormFieldLayout[M, field]) Copy() *BaseResolvableFormFieldLayout[M, context.FieldContext[M]] {
	var fields = make([]ResolvableFormField[context.FieldContext[M]], 0)
	for _, field := range brfl.Fields {
		fields = append(fields, field.Copy())
	}

	// Todo - columns may not copy correctly.
	return &BaseResolvableFormFieldLayout[M, context.FieldContext[M]]{
		BaseResolvableFormField: brfl.BaseResolvableFormField.Copy(),
		Fields:                  fields,
		Columns:                 brfl.Columns,
	}
}
