package columns

import (
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
)

type TextColumn struct {
	column.ColumConcrete
}

func NewConcreteTextColumn(key string) *TextColumn {
	return &TextColumn{
		ColumConcrete: *column.NewColumn(key),
	}
}

func (tc *TextColumn) SetKey(key string) *TextColumn {
	tc.Key = key
	return tc
}

func (tc *TextColumn) SetLabel(label string) *TextColumn {
	tc.LabelStr = label
	return tc
}

func (tc *TextColumn) SetSortable(sortable bool) *TextColumn {
	tc.SortableBool = sortable
	return tc
}

func (tc *TextColumn) SetSearchable(searchable bool) *TextColumn {
	tc.SearchableBool = searchable
	return tc
}

func (tc *TextColumn) SetWidth(width string) *TextColumn {
	tc.WidthStr = width
	return tc
}

func (tc *TextColumn) SetSearchQuery(callback func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)) *TextColumn {
	tc.SearchQueryFn = callback
	return tc
}

func (tc *TextColumn) SetSortQuery(callback func(query *gorm.DB, ctx *context.ColumnSortQueryContext)) *TextColumn {
	tc.SortQueryFn = callback
	return tc
}
