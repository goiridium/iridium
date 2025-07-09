package core

import "iridium/view/components/fields"

type BaseForm struct {
	Schema []fields.Field
}

func NewForm(schema ...fields.Field) *BaseForm {
	return &BaseForm{
		Schema: schema,
	}
}

func (f *BaseForm) GetSchema() []fields.Field {
	return f.Schema
}
