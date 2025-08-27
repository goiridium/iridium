package columns

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table/column"
	"gorm.io/gorm"
)

type BooleanColumn struct {
	column.ConcreteColumn
}

func NewBooleanColumn(key string) *BooleanColumn {
	return &BooleanColumn{
		ConcreteColumn: *column.NewColumn(key),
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

func (bc *BooleanColumn) SetSearchQuery(callback func(query *gorm.DB, ctx context.ColumnSearchQueryContext)) *BooleanColumn {
	bc.SearchQueryFn = callback
	return bc
}

func (bc *BooleanColumn) SetSortQuery(callback func(query *gorm.DB, ctx context.ColumnSortQueryContext)) *BooleanColumn {
	bc.SortQueryFn = callback
	return bc
}
