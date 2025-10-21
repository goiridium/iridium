package action

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/layout/menu"
)

type RowGroupedActionsResolvable[T any] struct {
	Menu    menu.MenuResolvable[*context.TableRowActionContext[T]]
	Trigger blocks.ButtonResolvable[*context.TableRowActionContext[T]]
	Driver  driver.IDriver[T]
}

func NewRowGroupedActionsResolvable[T any]() *RowGroupedActionsResolvable[T] {
	rgar := &RowGroupedActionsResolvable[T]{
		Menu:    *menu.NewMenuResolvable[*context.TableRowActionContext[T]](),
		Trigger: *blocks.NewButtonResolvable[*context.TableRowActionContext[T]]("Actions"),
	}
	return rgar
}

// Setters

func (rgar *RowGroupedActionsResolvable[T]) SetDriver(driver driver.IDriver[T]) *RowGroupedActionsResolvable[T] {
	rgar.Driver = driver
	return rgar
}

// Other

func (rgar *RowGroupedActionsResolvable[T]) Resolve(ctx *context.TableRowActionContext[T]) *RowGroupedActionsConcrete {
	return bootstrap.MustResolveConcreteWithContext[*RowGroupedActionsResolvable[T], *RowGroupedActionsConcrete, *context.TableRowActionContext[T]](
		ctx, resolvers.GroupedActionResolver, rgar,
	)
}
