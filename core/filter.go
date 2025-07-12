package core

type Filters interface {
	GetField() Field
}

type Filter struct {
	Field Field
}

func (f *Filter) GetLabel() string {
	return f.Field.GetLabel()
}

func (f *Filter) GetField() Field {
	return f.Field
}
