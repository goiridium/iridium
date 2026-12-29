package ctxtable

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/internal/routeparam"
	"github.com/goiridium/iridium/network/request"
)

// InlineEdit contains the trusted record and submitted state for an editable
// table cell. The record is always reloaded by ID before this context is built.
type InlineEdit[T core.Model] struct {
	ctxbase.Context
	Model        *T
	Driver       driver.IDriver[T]
	ColumnKey    string
	State        []string
	TableRequest request.TableRequest
}

// Param returns a route value. "id" is the row's record ID, as in a row's
// action (TableRowAction).
func (i *InlineEdit[T]) Param(name string) string {
	if name == "id" && i.Model != nil {
		return core.GetID[T](i.Model)
	}
	return i.Context.Param(name)
}

// IntParam validates a bounded integer route value.
func (i *InlineEdit[T]) IntParam(name string, minValue, maxValue int) (int, error) {
	return routeparam.IntValue(name, i.Param(name), minValue, maxValue)
}

func (i *InlineEdit[T]) RefreshTable() {
	i.Trigger("refresh-table", nil)
}
