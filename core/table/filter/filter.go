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
	Field      field.Field
	Query      func(query *gorm.DB, ctx FilterQueryContext)
	Pinned     bool
	AboveTable bool
}

func (f *Filter) GetLabel() string {
	return f.Field.GetLabel()
}

func (f *Filter) GetField() field.Field {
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

func (f *Filter) SetAboveTable(aboveTable bool) *Filter {
	f.AboveTable = aboveTable
	return f
}

func (f *Filter) IsAboveTable() bool {
	return f.AboveTable
}
