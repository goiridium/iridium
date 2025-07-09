package core

type BaseForm struct {
	Schema []Field
}

func NewForm(schema ...Field) *BaseForm {
	return &BaseForm{
		Schema: schema,
	}
}

func (f *BaseForm) GetSchema() []Field {
	return f.Schema
}
