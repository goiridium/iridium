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
	Key         string
	Label       string
	Sortable    bool
	SortQuery   func(query *gorm.DB, ctx context.ColumnSortQueryContext)
	Searchable  bool
	SearchQuery func(query *gorm.DB, ctx context.ColumnSearchQueryContext)
	Width       string
	Attributes  templ.Attributes
}

func NewColumn(key string) *ConcreteColumn {
	return &ConcreteColumn{
		Key:        key,
		Label:      key,
		Sortable:   true,
		Searchable: false,
		Width:      "w-4",
		SortQuery: func(query *gorm.DB, ctx context.ColumnSortQueryContext) {
			query.Order(ctx.Name + " " + ctx.Value.String())
		},
		SearchQuery: func(query *gorm.DB, ctx context.ColumnSearchQueryContext) {
			query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
		},
	}
}

func (bc *ConcreteColumn) GetKey() string {
	return bc.Key
}

func (bc *ConcreteColumn) GetLabel() string {
	return bc.Label
}

func (bc *ConcreteColumn) GetSortable() bool {
	return bc.Sortable
}

func (bc *ConcreteColumn) GetSearchable() bool {
	return bc.Searchable
}

func (bc *ConcreteColumn) GetWidth() string {
	return bc.Width
}

func (bc *ConcreteColumn) GetAttributes() templ.Attributes {
	return bc.Attributes
}

func (bc *ConcreteColumn) GetSearchQuery() func(query *gorm.DB, ctx context.ColumnSearchQueryContext) {
	return bc.SearchQuery
}

func (bc *ConcreteColumn) GetSortQuery() func(query *gorm.DB, ctx context.ColumnSortQueryContext) {
	return bc.SortQuery
}
