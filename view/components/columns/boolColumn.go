package columns

import (
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
)

type BooleanColumn struct {
	column.ColumConcrete
}

func NewBooleanColumn(key string) *BooleanColumn {
	return &BooleanColumn{
		ColumConcrete: *column.NewColumn(key),
	}
}

func (bc *BooleanColumn) SetKey(key string) *BooleanColumn {
	bc.Key = key
	return bc
}

func (bc *BooleanColumn) SetLabel(label string) *BooleanColumn {
	bc.LabelStr = label
	return bc
}

func (bc *BooleanColumn) SetSortable(sortable bool) *BooleanColumn {
	bc.SortableBool = sortable
	return bc
}

func (bc *BooleanColumn) SetSearchable(searchable bool) *BooleanColumn {
	bc.SearchableBool = searchable
	return bc
}

func (bc *BooleanColumn) SetWidth(width string) *BooleanColumn {
	bc.WidthStr = width
	return bc
}

func (bc *BooleanColumn) SetSearchQuery(callback func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)) *BooleanColumn {
	bc.SearchQueryFn = callback
	return bc
}

func (bc *BooleanColumn) SetSortQuery(callback func(query *gorm.DB, ctx *context.ColumnSortQueryContext)) *BooleanColumn {
	bc.SortQueryFn = callback
	return bc
}
