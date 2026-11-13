package components

import (
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type IconColumnCellResolvable[T core.Model] struct {
	IconObj tools.Resolvable[*ctxDriver.TableCell[T], *icon.Icon]
}

func (iccr *IconColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCell[T]) *IconColumnCellConcrete {
	return registry.MustResolveConcreteWithContext[*IconColumnCellResolvable[T], *IconColumnCellConcrete, *ctxDriver.TableCell[T]](
		ctx, resolvers.IconColumnResolver, iccr,
	)
}

type IconColumnCellConcrete struct {
	IconObj *icon.Icon
}
