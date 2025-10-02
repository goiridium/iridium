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
	GetSearchQuery() func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)
	GetSortQuery() func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
	GetWidth() string
	GetAttributes() templ.Attributes
	Component(value string) templ.Component
}
