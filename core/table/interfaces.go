package table

import "github.com/asosick/iridium/core/context"

type IResolvableColumn[M any] interface {
	GetKey() string
	IsHidden(context *context.ColumnContext) bool
	GetProcessValue() func(model M, rawValue any, columnCtx context.ColumnContext) any
	Resolve(context *context.ColumnContext) Column
}
