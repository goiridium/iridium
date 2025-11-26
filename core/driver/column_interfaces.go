package driver

import (
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type IDriverColumn[T core.Model] interface {
	GetKey() string
	IsSearchable() bool
	IsSortable() bool

	GetGormSearchQuery() func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)
	GetGormSortQuery() func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
	GetArraySearchQuery() func(items []T, ctx *context.ColumnSearchQueryContext) []T
	GetArraySortQuery() func(items []T, ctx *context.ColumnSortQueryContext) []T
	GetApiSearchQuery() func(params map[string]string, ctx *context.ColumnSearchQueryContext)
	GetApiSortQuery() func(params map[string]string, ctx *context.ColumnSortQueryContext)
}
