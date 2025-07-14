package columns

import "iridium/core"

type BooleanColumn struct {
	core.BaseColumn
}

func NewBooleanColumn(key string) *BooleanColumn {
	return &BooleanColumn{
		BaseColumn: *core.NewColumn(key),
	}
}

func (bc *BooleanColumn) SetKey(key string) *BooleanColumn {
	bc.Key = key
	return bc
}

func (bc *BooleanColumn) SetLabel(label string) *BooleanColumn {
	bc.Label = label
	return bc
}

func (bc *BooleanColumn) SetSortable(sortable bool) *BooleanColumn {
	bc.Sortable = sortable
	return bc
}

func (bc *BooleanColumn) SetSearchable(searchable bool) *BooleanColumn {
	bc.Searchable = searchable
	return bc
}

func (bc *BooleanColumn) SetWidth(width string) *BooleanColumn {
	bc.Width = width
	return bc
}
