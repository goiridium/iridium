package core

type Form[T any] interface {
	GetSchema() []ResolvableField
	GetHeaderActions() []*CoreAction[T]
}

type BaseForm[T any] struct {
	Schema        []ResolvableField
	HeaderActions []*CoreAction[T]
}

func NewForm[T any](schema ...ResolvableField) *BaseForm[T] {

	return &BaseForm[T]{
		Schema: schema,
	}
}

func (f *BaseForm[T]) GetSchema() []ResolvableField {
	return f.Schema
}

func (f *BaseForm[T]) SetSchema(schema ...ResolvableField) *BaseForm[T] {
	f.Schema = schema
	return f
}

func (f *BaseForm[T]) GetHeaderActions() []*CoreAction[T] {
	return f.HeaderActions
}

func (f *BaseForm[T]) SetHeaderActions(actions ...*CoreAction[T]) *BaseForm[T] {
	f.HeaderActions = actions
	return f
}

//func (f *BaseForm[T]) GetResolvedFields() []Field {
//	var fields []Field
//	for _, resolvableField := range f.Schema {
//		fields = append(fields, resolvableField.Resolve(&context.FieldContext{}))
//	}
//
//}
