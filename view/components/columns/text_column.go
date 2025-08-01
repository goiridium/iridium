package columns

import (
	"gorm.io/gorm"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table"
)

type TextColumn struct {
	table.ConcreteColumn
}

func NewConcreteTextColumn(key string) *TextColumn {
	return &TextColumn{
		ConcreteColumn: *table.NewColumn(key),
	}
}

func (tc *TextColumn) SetKey(key string) *TextColumn {
	tc.Key = key
	return tc
}

func (tc *TextColumn) SetLabel(label string) *TextColumn {
	tc.Label = label
	return tc
}

func (tc *TextColumn) SetSortable(sortable bool) *TextColumn {
	tc.Sortable = sortable
	return tc
}

func (tc *TextColumn) SetSearchable(searchable bool) *TextColumn {
	tc.Searchable = searchable
	return tc
}

func (tc *TextColumn) SetWidth(width string) *TextColumn {
	tc.Width = width
	return tc
}

func (tc *TextColumn) SetSearchQuery(callback func(query *gorm.DB, ctx context.ColumnSearchQueryContext)) *TextColumn {
	tc.SearchQuery = callback
	return tc
}

func (tc *TextColumn) SetSortQuery(callback func(query *gorm.DB, ctx context.ColumnSortQueryContext)) *TextColumn {
	tc.SortQuery = callback
	return tc
}
