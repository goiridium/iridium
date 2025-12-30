package components

import (
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/view/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/util"
)

type IconColumnCellResolvable[T core.Model] struct {
	IconObj util.Resolvable[*ctxDriver.TableCellContext[T], *icon.Icon]
}

func (iccr *IconColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCellContext[T]) *IconColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*IconColumnCellResolvable[T], *IconColumnCellConcrete, *ctxDriver.TableCellContext[T]](
		ctx, resolvers.IconColumnResolver, iccr,
	)
}

type IconColumnCellConcrete struct {
	IconObj *icon.Icon
}
