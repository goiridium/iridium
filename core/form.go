package core

type Form[T any] interface {
	GetSchema() []Field
	GetHeaderActions() []*CoreAction[T]
}

type BaseForm[T any] struct {
	Schema        []Field
	HeaderActions []*CoreAction[T]
}

func NewForm[T any](schema ...ResolvableField[]) *BaseForm[T] {
	return &BaseForm[T]{
		Schema: schema,
	}
}

func (f *BaseForm[T]) GetSchema() []Field {
	return f.Schema
}

func (f *BaseForm[T]) SetSchema(schema ...Field) *BaseForm[T] {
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
