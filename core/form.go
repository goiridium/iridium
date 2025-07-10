package core

type Form[T any] interface {
	GetSchema() []Field
	GetHeaderActions() []*CoreAction[T]
}

type Table[T any] interface {
	GetColumns() []Column
	GetHeaderActions() []*CoreAction[T]
}

type BaseForm[T any] struct {
	Schema        []Field
	HeaderActions []*CoreAction[T]
}

type BaseTable[T any] struct {
	Columns       []Column
	HeaderActions []*CoreAction[T]
}

func NewForm[T any](schema ...Field) *BaseForm[T] {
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

func NewTable[T any](schema ...Column) *BaseTable[T] {
	return &BaseTable[T]{
		Columns: schema,
	}
}

func (t *BaseTable[T]) GetColumns() []Column {
	return t.Columns
}

func (t *BaseTable[T]) SetColumns(schema ...Column) *BaseTable[T] {
	t.Columns = schema
	return t
}

func (t *BaseTable[T]) GetHeaderActions() []*CoreAction[T] {
	return t.HeaderActions
}

func (t *BaseTable[T]) SetHeaderActions(actions ...*CoreAction[T]) *BaseTable[T] {
	t.HeaderActions = actions
	return t
}
