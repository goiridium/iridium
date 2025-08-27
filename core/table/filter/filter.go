package filter

import (
	"github.com/asosick/iridium/core/field"
	"gorm.io/gorm"
)

type Filters interface {
	GetField() field.Field
	GetQuery() func(query *gorm.DB, ctx FilterQueryContext)
	IsPinned() bool
	IsAboveTable() bool
}

type FilterQueryContext struct {
	Name  string
	Value string
}

type Filter struct {
	Field          field.Field
	QueryFn        func(query *gorm.DB, ctx FilterQueryContext)
	PinnedBool     bool
	AboveTableBool bool
}

func (f *Filter) GetLabel() string {
	return f.Field.GetLabel()
}

func (f *Filter) GetField() field.Field {
	return f.Field
}

func (f *Filter) GetQuery() func(query *gorm.DB, ctx FilterQueryContext) {
	return f.QueryFn
}

func (f *Filter) Query(customQuery func(query *gorm.DB, ctx FilterQueryContext)) *Filter {
	f.QueryFn = customQuery
	return f
}

func (f *Filter) IsPinned() bool {
	return f.PinnedBool
}

func (f *Filter) Pinned() *Filter {
	f.PinnedBool = true
	return f
}

func (f *Filter) AboveTable() *Filter {
	f.AboveTableBool = true
	return f
}

func (f *Filter) IsAboveTable() bool {
	return f.AboveTableBool
}
