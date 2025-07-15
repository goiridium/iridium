package core

import "gorm.io/gorm"

type Filters interface {
	GetField() Field
	GetQuery() func(query *gorm.DB, ctx FilterQueryContext)
	IsPinned() bool
}

type FilterQueryContext struct {
	Name  string
	Value string
}

type Filter struct {
	Field  Field
	Query  func(query *gorm.DB, ctx FilterQueryContext)
	Pinned bool
}

func (f *Filter) GetLabel() string {
	return f.Field.GetLabel()
}

func (f *Filter) GetField() Field {
	return f.Field
}

func (f *Filter) GetQuery() func(query *gorm.DB, ctx FilterQueryContext) {
	return f.Query
}

func (f *Filter) SetQuery(customQuery func(query *gorm.DB, ctx FilterQueryContext)) *Filter {
	f.Query = customQuery
	return f
}

func (f *Filter) IsPinned() bool {
	return f.Pinned
}

func (f *Filter) SetPinned(pinned bool) *Filter {
	f.Pinned = pinned
	return f
}
