package components

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type ResolvableRadio[M any, Context context.FieldContext[M]] struct {
	field.BaseResolvableFormField[M, context.FieldContext[M]]
	Options          util.Resolvable[context.FieldContext[M], collections.OrderedMap[string, string]]
	OptionAttributes util.Resolvable[context.FieldContext[M], map[string]templ.Attributes]
}

func NewResolvableRadio[M any](name string) *ResolvableRadio[M, context.FieldContext[M]] {
	return &ResolvableRadio[M, context.FieldContext[M]]{
		BaseResolvableFormField: field.BaseResolvableFormField[M, context.FieldContext[M]]{
			BaseResolvableField: field.BaseResolvableField[M, context.FieldContext[M]]{
				Name:     name,
				LabelStr: util.Resolvable[context.FieldContext[M], string]{StaticValue: name, IsStatic: true},
			},
		},
	}
}

func (r *ResolvableRadio[M, Context]) Resolve(ctx *context.FieldContext[M], withValidation bool) field.Field {
	return &ConcreteRadio{
		BaseConcreteFormField: r.BaseResolvableFormField.Resolve(ctx, withValidation),
		Options:               r.Options.Get(ctx),
		OptionAttributes:      r.OptionAttributes.Get(ctx),
	}
}
