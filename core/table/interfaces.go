package table

import "iridium/core/context"

type IResolvableColumn interface {
	GetKey() string
	Resolve(context *context.ColumnContext) Column
}
