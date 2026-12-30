package columns

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/viewname"
)

type SelectColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	Select field.IField
}

func (s *SelectColumnInstance[T]) Component() templ.Component {
	return instanceView(viewname.SelectColumn, s, (*SelectColumnInstance[T]).cell)
}

// cell returns the column's cell, as a select column's view renders it.
func (s *SelectColumnInstance[T]) cell() *SelectCell {
	return &SelectCell{Cell: s.Cell(), Select: s.Select}
}

// SelectCell is a select column's resolved cell, as its view renders it.
type SelectCell struct {
	column.Cell
	Select field.IField
}
