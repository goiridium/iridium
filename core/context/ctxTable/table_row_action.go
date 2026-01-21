package ctxTable

import (
	"strconv"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type TableRowAction[T core.Model] struct {
	context.Context
	//Model is your underlying model. Note: Can be null! Please check.
	Model *T
	// RowIndex is the index of the row in the table's data slice shown to the user
	RowIndex int
}

func (a *TableRowAction[T]) GetSlugId() string {
	return strconv.Itoa(int(core.GetID[T](a.Model)))
}

func (a *TableRowAction[T]) RefreshTable() {
	a.Writer.Header().Set("HX-Trigger", "refresh-table")
}
