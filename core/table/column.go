package table

import (
	"github.com/a-h/templ"
	"gorm.io/gorm"
	"iridium/core/enum"
)

type Column interface {
	GetKey() string
	GetLabel() string
	GetSortable() bool
	GetSearchable() bool
	GetSearchQuery() func(query *gorm.DB, ctx ColumnSearchQueryContext)
	GetSortQuery() func(query *gorm.DB, ctx ColumnSortQueryContext)
	GetWidth() string
	GetAttributes() templ.Attributes
	Component(value string) templ.Component
}

type ColumnSearchQueryContext struct {
	Name  string
	Value string
}

type ColumnSortQueryContext struct {
	Name  string
	Value enum.SortIconDirection
}

type BaseColumn struct {
	Key         string
	Label       string
	Sortable    bool
	SortQuery   func(query *gorm.DB, ctx ColumnSortQueryContext)
	Searchable  bool
	SearchQuery func(query *gorm.DB, ctx ColumnSearchQueryContext)
	Width       string
	Attributes  templ.Attributes
}

func NewColumn(key string) *BaseColumn {
	return &BaseColumn{
		Key:        key,
		Label:      key,
		Sortable:   true,
		Searchable: false,
		Width:      "w-4",
		SortQuery: func(query *gorm.DB, ctx ColumnSortQueryContext) {
			query.Order(ctx.Name + " " + ctx.Value.String())
		},
		SearchQuery: func(query *gorm.DB, ctx ColumnSearchQueryContext) {
			query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
		},
	}
}

func (bc *BaseColumn) GetKey() string {
	return bc.Key
}

func (bc *BaseColumn) GetLabel() string {
	return bc.Label
}

func (bc *BaseColumn) GetSortable() bool {
	return bc.Sortable
}

func (bc *BaseColumn) GetSearchable() bool {
	return bc.Searchable
}

func (bc *BaseColumn) GetWidth() string {
	return bc.Width
}

func (bc *BaseColumn) GetAttributes() templ.Attributes {
	return bc.Attributes
}

func (bc *BaseColumn) GetSearchQuery() func(query *gorm.DB, ctx ColumnSearchQueryContext) {
	return bc.SearchQuery
}

func (bc *BaseColumn) GetSortQuery() func(query *gorm.DB, ctx ColumnSortQueryContext) {
	return bc.SortQuery
}
