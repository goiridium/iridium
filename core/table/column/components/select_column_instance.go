package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/table/column"
)

type SelectColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	Select field.IField
}

func (s *SelectColumnInstance[T]) Component() templ.Component {
	return instanceView(views.SelectColumn, s, (*SelectColumnInstance[T]).cell)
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
