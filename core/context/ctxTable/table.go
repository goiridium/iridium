package ctxTable

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/network/request"
)
import "github.com/iridiumgo/iridium/core"

type Table[M core.Model] struct {
	context.Context
	TableRequest request.TableRequest
	TableFEID    string
}

func (tcm *Table[M]) RefreshTable() {
	tcm.Writer.Header().Set("HX-Trigger", "refresh-table")
}
