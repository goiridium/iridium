package core

type Filters interface {
	GetLabel() string
}

type Filter struct {
	Label string
	Key   string
}

func (f *Filter) GetLabel() string {
	return f.Label
}

func NewFilter(label string) *Filter {
	return &Filter{
		Label: label,
		Key:   label,
	}
}

type SelectFilter struct {
	Filter
}
