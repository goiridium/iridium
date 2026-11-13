package ctxTable

import (
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/network/request"
)
import "github.com/goiridium/iridium/core"

type Table[M core.Model] struct {
	ctxBase.Context
	TableRequest request.TableRequest
	TableFEID    string
}

// RefreshTable asks the client to refresh its tables, keeping the other
// triggers already on the response (notifications, navigation refresh).
func (tcm *Table[M]) RefreshTable() {
	tcm.Trigger("refresh-table", nil)
}
