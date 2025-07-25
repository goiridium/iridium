package table

import "iridium/core/context"

type IResolvableColumn[M any] interface {
	GetKey() string
	IsHidden(context *context.ColumnContext) bool
	GetStateCallback() func(ctx *context.TableCellContext[M]) any
	Resolve(context *context.ColumnContext) Column
}
