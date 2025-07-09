package core

type Form interface {
	GetSchema() []Field
	GetHeaderActions() []Action
}

type BaseForm struct {
	Schema        []Field
	HeaderActions []Action
}

func NewForm(schema ...Field) *BaseForm {
	return &BaseForm{
		Schema: schema,
	}
}

func (f *BaseForm) GetSchema() []Field {
	return f.Schema
}

func (f *BaseForm) SetSchema(schema ...Field) *BaseForm {
	f.Schema = schema
	return f
}

func (f *BaseForm) GetHeaderActions() []Action {
	return f.HeaderActions
}

func (f *BaseForm) SetHeaderActions(actions ...Action) *BaseForm {
	f.HeaderActions = actions
	return f
}
