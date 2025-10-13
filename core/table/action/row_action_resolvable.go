package action

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/util"
)

type RowActionResolvable[T any] struct {
	actions.ActionResolvable[*context.TableRowActionContext[T]]
	Driver driver.IDriver[T]
}

func NewRowActionResolvable[T any](name string) *RowActionResolvable[T] {
	return &RowActionResolvable[T]{}
}

// Inherited

func (rar *RowActionResolvable[T]) Text(text string) *RowActionResolvable[T] {
	util.SetFieldValue(&rar.TextStr, text)
	return rar
}

func (rar *RowActionResolvable[T]) TextFn(fn func(ctx *context.TableRowActionContext[T]) string) *RowActionResolvable[T] {
	util.SetFieldValue(&rar.TextStr, fn)
	return rar
}

func (rar *RowActionResolvable[T]) Callback(fn func(ctx *context.TableRowActionContext[T])) *RowActionResolvable[T] {
	rar.HandlerFn = fn
	return rar
}

// Resolvers

func (rar *RowActionResolvable[T]) Resolve(ctx *context.TableRowActionContext[T]) *RowActionConcrete {
	return bootstrap.MustResolveConcreteWithContext[*RowActionResolvable[T], *RowActionConcrete, *context.TableRowActionContext[T]](
		ctx, resolvers.RowActionResolver, rar,
	)
}
