package ctxDriver

import (
	"github.com/goiridium/iridium/core/context"
	"github.com/goiridium/iridium/network/request"
)

// TableResolve is used only while resolving a table driver. Filters are still
// raw request values here; filter query callbacks validate them later.
type TableResolve struct {
	context.Context
	TableRequest request.TableRequest
}
