package ctxTable

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/request"
)

// InlineEdit contains the trusted record and submitted state for an editable
// table cell. The record is always reloaded by ID before this context is built.
type InlineEdit[T core.Model] struct {
	context.Context
	Model        *T
	Driver       driver.IDriver[T]
	ColumnKey    string
	State        []string
	TableRequest request.TableRequest
}

func (i *InlineEdit[T]) RefreshTable() {
	i.AppendHXTrigger("refresh-table", nil)
}
