package components

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/tools"
)

type IconColumnCellResolvable[T core.Model] struct {
	IconObj tools.Resolvable[*ctxDriver.TableCell[T], *icon.Icon]
}

func (iccr *IconColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCell[T]) *IconColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*IconColumnCellResolvable[T], *IconColumnCellConcrete, *ctxDriver.TableCell[T]](
		ctx, resolvers.IconColumnResolver, iccr,
	)
}

type IconColumnCellConcrete struct {
	IconObj *icon.Icon
}
