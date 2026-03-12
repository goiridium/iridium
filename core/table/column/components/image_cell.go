package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/tools"
)

type ImageColumnCellResolvable[T core.Model] struct {
	PathStr     tools.Resolvable[*ctxDriver.TableCell[T], string]
	AltPathStr  tools.Resolvable[*ctxDriver.TableCell[T], string]
	RoundedBool tools.Resolvable[*ctxDriver.TableCell[T], bool]
}

func (iccr *ImageColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCell[T]) *ImageColumnCellConcrete {
	return bootstrap.MustResolveConcreteWithContext[*ImageColumnCellResolvable[T], *ImageColumnCellConcrete, *ctxDriver.TableCell[T]](
		ctx, resolvers.ImageColumnResolver, iccr,
	)
}

type ImageColumnCellConcrete struct {
	PathStr     string
	AltPathStr  string
	RoundedBool bool
}
