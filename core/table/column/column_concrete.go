package column

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"gorm.io/gorm"
)

type Column interface {
	GetKey() string
	GetLabel() string
	GetSortable() bool
	GetSearchable() bool
	GetSearchQuery() func(query *gorm.DB, ctx context.ColumnSearchQueryContext)
	GetSortQuery() func(query *gorm.DB, ctx context.ColumnSortQueryContext)
	GetWidth() string
	GetAttributes() templ.Attributes
	Component(value string) templ.Component
}

type ConcreteColumn struct {
	Key            string
	LabelStr       string
	SortableBool   bool
	SortQueryFn    func(query *gorm.DB, ctx context.ColumnSortQueryContext)
	SearchableBool bool
	SearchQueryFn  func(query *gorm.DB, ctx context.ColumnSearchQueryContext)
	WidthStr       string
	AttributesMap  templ.Attributes
}

func NewColumn(key string) *ConcreteColumn {
	return &ConcreteColumn{
		Key:            key,
		LabelStr:       key,
		SortableBool:   true,
		SearchableBool: false,
		WidthStr:       "w-4",
		SortQueryFn: func(query *gorm.DB, ctx context.ColumnSortQueryContext) {
			query.Order(ctx.Name + " " + ctx.Value.String())
		},
		SearchQueryFn: func(query *gorm.DB, ctx context.ColumnSearchQueryContext) {
			query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
		},
	}
}

func (bc *ConcreteColumn) GetKey() string {
	return bc.Key
}

func (bc *ConcreteColumn) GetLabel() string {
	return bc.LabelStr
}

func (bc *ConcreteColumn) GetSortable() bool {
	return bc.SortableBool
}

func (bc *ConcreteColumn) GetSearchable() bool {
	return bc.SearchableBool
}

func (bc *ConcreteColumn) GetWidth() string {
	return bc.WidthStr
}

func (bc *ConcreteColumn) GetAttributes() templ.Attributes {
	return bc.AttributesMap
}

func (bc *ConcreteColumn) GetSearchQuery() func(query *gorm.DB, ctx context.ColumnSearchQueryContext) {
	return bc.SearchQueryFn
}

func (bc *ConcreteColumn) GetSortQuery() func(query *gorm.DB, ctx context.ColumnSortQueryContext) {
	return bc.SortQueryFn
}
