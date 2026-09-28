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

// RefreshTable asks the client to refresh its tables, keeping the other
// triggers already on the response (notifications, navigation refresh).
func (tcm *Table[M]) RefreshTable() {
	tcm.AppendHXTrigger("refresh-table", nil)
}
