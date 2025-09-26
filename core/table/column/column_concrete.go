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

type ColumConcrete struct {
	Key            string
	LabelStr       string
	SortableBool   bool
	SortQueryFn    func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
	SearchableBool bool
	SearchQueryFn  func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)
	WidthStr       string
	AttributesMap  templ.Attributes
}

func NewColumn(key string) *ColumConcrete {
	return &ColumConcrete{
		Key:            key,
		LabelStr:       key,
		SortableBool:   true,
		SearchableBool: false,
		WidthStr:       "w-4",
		SortQueryFn: func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
			query.Order(ctx.Name + " " + ctx.Value.String())
		},
		SearchQueryFn: func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
			query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
		},
	}
}

func (bc *ColumConcrete) GetKey() string {
	return bc.Key
}

func (bc *ColumConcrete) GetLabel() string {
	return bc.LabelStr
}

func (bc *ColumConcrete) GetSortable() bool {
	return bc.SortableBool
}

func (bc *ColumConcrete) GetSearchable() bool {
	return bc.SearchableBool
}

func (bc *ColumConcrete) GetWidth() string {
	return bc.WidthStr
}

func (bc *ColumConcrete) GetAttributes() templ.Attributes {
	return bc.AttributesMap
}

func (bc *ColumConcrete) GetSearchQuery() func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
	return bc.SearchQueryFn
}

func (bc *ColumConcrete) GetSortQuery() func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
	return bc.SortQueryFn
}
