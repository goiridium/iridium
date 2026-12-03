package ctxdriver

import (
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/network/request"
)

// TableResolve is used only while resolving a table driver. Filters are still
// raw request values here; filter query callbacks validate them later.
type TableResolve struct {
	ctxbase.Context
	TableRequest request.TableRequest
}
