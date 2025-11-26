package components

import (
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type IconColumnCellResolvable[T core.Model] struct {
	IconObj util.Resolvable[*context.TableCellContext[T], *icon.Icon]
}

func (iccr *IconColumnCellResolvable[T]) Resolve(ctx *context.TableCellContext[T]) *IconColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*IconColumnCellResolvable[T], *IconColumnCellConcrete, *context.TableCellContext[T]](
		ctx, resolvers.IconColumnResolver, iccr,
	)
}

type IconColumnCellConcrete struct {
	IconObj *icon.Icon
}
