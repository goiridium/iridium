package column

import (
	"github.com/a-h/templ"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core/context"
)

type IColumn interface {
	GetKey() string
	GetLabel() string
	GetSortable() bool
	GetSearchable() bool
	GetWidth() string
	GetAttributes() templ.Attributes
	Component(value string) templ.Component

	// Query methods - returns nil if not supported
	GetGormSearchQuery() func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)
	GetGormSortQuery() func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
	GetArraySearchQuery() func(items []interface{}, ctx *context.ColumnSearchQueryContext) []interface{}
	GetArraySortQuery() func(items []interface{}, ctx *context.ColumnSortQueryContext) []interface{}
	GetApiSearchQuery() func(params map[string]string, ctx *context.ColumnSearchQueryContext)
	GetApiSortQuery() func(params map[string]string, ctx *context.ColumnSortQueryContext)
}

// Legacy methods for backwards compatibility
func (bc *ColumConcrete) GetSearchQuery() func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
	return bc.GetGormSearchQuery()
}

func (bc *ColumConcrete) GetSortQuery() func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
	return bc.GetGormSortQuery()
}
