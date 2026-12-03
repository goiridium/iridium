package ctxtable

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/driver"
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

func (i *InlineEdit[T]) RefreshTable() {
	i.Trigger("refresh-table", nil)
}
