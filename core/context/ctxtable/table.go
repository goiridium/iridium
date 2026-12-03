package ctxtable

import (
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/network/request"
)
import "github.com/goiridium/iridium/core"

type Table[M core.Model] struct {
	ctxbase.Context
	TableRequest request.TableRequest
	TableFEID    string
}

// RefreshTable asks the client to refresh its tables, keeping the other
// triggers already on the response (notifications, navigation refresh).
func (tcm *Table[M]) RefreshTable() {
	tcm.Trigger("refresh-table", nil)
}
