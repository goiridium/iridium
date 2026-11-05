package components

import (
	stdcontext "context"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/internal/format"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/i18n"
)

type TextColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	TextColumnCellConcrete
}

func (t *TextColumnInstance[T]) Component() templ.Component {
	return instanceView(views.TextColumn, t, (*TextColumnInstance[T]).cell)
}

// cell returns the column's cell, as a text column's view renders it.
func (t *TextColumnInstance[T]) cell() *TextCell {
	return &TextCell{Cell: t.Cell(), TextColumnCellConcrete: t.TextColumnCellConcrete}
}

func (t *TextColumnInstance[T]) DisplayValue(ctx stdcontext.Context) string {
	return displayValue(t.ValueStr, t.NumericBool, ctx)
}

// TextCell is a text column's resolved cell, as its view renders it.
type TextCell struct {
	column.Cell
	TextColumnCellConcrete
}

// DisplayValue returns the cell text. Numeric columns group plain decimal
// values with the request locale's separators; anything else is shown as is.
func (t *TextCell) DisplayValue(ctx stdcontext.Context) string {
	return displayValue(t.ValueStr, t.NumericBool, ctx)
}

func displayValue(value string, numeric bool, ctx stdcontext.Context) string {
	if !numeric {
		return value
	}
	return format.Number(value, i18n.Locale(ctx))
}
